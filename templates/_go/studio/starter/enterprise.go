package starter

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/tenant"
)

func ShowEnterprise(r *web.Request) *web.Response {
	if !Capabilities()["approvals"] && !Capabilities()["webhooks"] {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	if err := Require(r, user.ID, "enterprise.read"); err != nil {
		return web.Fail(err)
	}
	orgID := TenantID(r)
	approvalsBase := db.Table("starter_approvals")
	exportsBase := db.Table("starter_exports")
	webhooksBase := db.Table("starter_webhook_inbox")
	if orgID != 0 {
		approvalsBase = approvalsBase.Where("organization_id", "=", orgID)
		exportsBase = exportsBase.Where("organization_id", "=", orgID)
		webhooksBase = webhooksBase.Where("organization_id", "=", orgID)
	}
	approvals, err := approvalsBase.OrderByDesc("id").Limit(50).Get[models.Approval](r)
	if err != nil {
		return web.Fail(err)
	}
	exports, err := exportsBase.OrderByDesc("id").Limit(50).Get[models.Export](r)
	if err != nil {
		return web.Fail(err)
	}
	webhooks, err := webhooksBase.OrderByDesc("id").Limit(50).Get[models.WebhookInbox](r)
	if err != nil {
		return web.Fail(err)
	}
	endpointsBase := db.Table("starter_webhook_endpoints")
	deliveriesBase := db.Table("starter_webhook_deliveries")
	if orgID != 0 {
		endpointsBase = endpointsBase.Where("organization_id", "=", orgID)
		deliveriesBase = deliveriesBase.Where("organization_id", "=", orgID)
	}
	endpoints, err := endpointsBase.OrderBy("id").Get[models.WebhookEndpoint](r)
	if err != nil {
		return web.Fail(err)
	}
	deliveries, err := deliveriesBase.OrderByDesc("id").Limit(50).Get[models.WebhookDelivery](r)
	if err != nil {
		return web.Fail(err)
	}
	endpointRows := make([]map[string]any, 0, len(endpoints))
	for _, endpoint := range endpoints {
		endpointRows = append(endpointRows, map[string]any{"id": endpoint.ID, "url": endpoint.URL, "active": endpoint.Active})
	}
	deliveryRows := make([]map[string]any, 0, len(deliveries))
	for _, delivery := range deliveries {
		deliveryRows = append(deliveryRows, map[string]any{
			"id": delivery.ID, "topic": delivery.Topic, "status": delivery.Status, "attempts": delivery.Attempts,
		})
	}
	canManageWebhooks, err := Can(r, user.ID, "enterprise.manage")
	if err != nil {
		return web.Fail(err)
	}
	approvalRows := make([]map[string]any, 0, len(approvals))
	for _, approval := range approvals {
		approvalRows = append(approvalRows, map[string]any{
			"id": strconv.FormatInt(approval.ID, 10), "title": approval.Subject, "status": approval.Status,
		})
	}
	exportRows := make([]map[string]any, 0, len(exports))
	for _, export := range exports {
		exportRows = append(exportRows, map[string]any{
			"id": strconv.FormatInt(export.ID, 10), "resource": export.Resource, "status": export.Status,
			"row_count": export.RowCount, "truncated": export.Truncated,
		})
	}
	webhookRows := make([]map[string]any, 0, len(webhooks))
	for _, webhook := range webhooks {
		webhookRows = append(webhookRows, map[string]any{
			"token_id": webhook.TokenID, "event_id": webhook.EventID, "topic": webhook.Topic,
			"received_at": webhook.ReceivedAt,
		})
	}
	canApprove, err := Can(r, user.ID, "enterprise.approve")
	if err != nil {
		return web.Fail(err)
	}
	canExport, err := Can(r, user.ID, "enterprise.export")
	if err != nil {
		return web.Fail(err)
	}
	secret, _ := r.Session().Value[string]("webhook_secret")
	notice, _ := r.Session().Value[string]("webhook_notice")
	return inertia.Render("Starter/Enterprise", inertia.Props{
		"approvals": approvalRows, "exports": exportRows, "webhooks": webhookRows,
		"endpoints": endpointRows, "deliveries": deliveryRows,
		"can_approve": canApprove, "can_export": canExport, "can_manage_webhooks": canManageWebhooks,
		"webhook_secret": nullableString(secret), "webhook_notice": nullableString(notice),
	})
}

type approvalForm struct {
	Title string `json:"title"`
}

func RequestApproval(r *web.Request) *web.Response {
	if !Capabilities()["approvals"] {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	if err := Require(r, user.ID, "enterprise.read"); err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[approvalForm]()
	if err != nil {
		return web.Fail(err)
	}
	title := strings.TrimSpace(form.Title)
	if title == "" || len(title) > 160 {
		return web.Invalid("title", "The approval title is required.")
	}
	if _, err := db.Table("starter_approvals").InsertGetID(r, db.Values{
		"organization_id": TenantID(r), "requested_by": user.ID, "subject": title,
		"status": "waiting", "created_at": time.Now().UTC(),
	}); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, user.ID, "approval.request", "approval", 0, "success", `{"title":"`+title+`"}`)
	Flash(r, "Approval requested.")
	return web.Back()
}

type decisionForm struct {
	Decision string `json:"decision"`
}

func DecideApproval(r *web.Request) *web.Response {
	if !Capabilities()["approvals"] {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	if err := Require(r, user.ID, "enterprise.approve"); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("approval")
	if err != nil {
		return web.Fail(err)
	}
	approval, err := db.Table("starter_approvals").Find[models.Approval](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if TenantID(r) != 0 && approval.OrganizationID != TenantID(r) {
		return web.Abort(404)
	}
	form, err := r.Bind[decisionForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Decision != "approved" && form.Decision != "rejected" {
		return web.Invalid("decision", "The decision must be approved or rejected.")
	}
	decided := time.Now().UTC()
	if _, err := db.Table("starter_approvals").Where("id", "=", id).Update(r, db.Values{
		"status": form.Decision, "decision_by": user.ID, "decided_at": decided,
	}); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, user.ID, "approval."+form.Decision, "approval", id, "success", `{}`)
	_ = DispatchWebhook(r, approval.OrganizationID, "approval."+form.Decision, map[string]any{"approval_id": id})
	Flash(r, "Approval "+form.Decision+".")
	return web.Back()
}

func RequestDocumentsExport(r *web.Request) *web.Response {
	if !Capabilities()["exports"] {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	if err := Require(r, user.ID, "enterprise.export"); err != nil {
		return web.Fail(err)
	}
	id, err := db.Table("starter_exports").InsertGetID(r, db.Values{
		"organization_id": TenantID(r), "user_id": user.ID, "resource": "documents",
		"status": "queued", "row_count": int64(0), "truncated": false,
		"created_at": time.Now().UTC(), "updated_at": time.Now().UTC(),
	})
	if err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.ExportDocuments{ExportID: id, OrganizationID: TenantID(r)}); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, user.ID, "export.documents", "export", id, "success", `{}`)
	Flash(r, "Export queued.")
	return web.Back()
}

func DownloadExport(r *web.Request) *web.Response {
	if !Capabilities()["exports"] {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	if err := Require(r, user.ID, "enterprise.export"); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("export")
	if err != nil {
		return web.Fail(err)
	}
	export, err := db.Table("starter_exports").Find[models.Export](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if TenantID(r) != 0 && export.OrganizationID != TenantID(r) {
		return web.Abort(404)
	}
	if export.Status != "ready" || export.Path == "" {
		return web.Abort(404)
	}
	return web.DiskDownload(storage.Use("local"), export.Path, "documents-"+strconv.FormatInt(export.ID, 10)+".csv")
}

// ReceiveWebhook verifies a signed inbound webhook and stores it with replay
// protection. It runs on the API route, without a session or CSRF token.
func ReceiveWebhook(r *web.Request) *web.Response {
	tokenID := r.PathValue("token")
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return web.Abort(400)
	}
	if len(body) == 0 || !json.Valid(body) {
		return web.Abort(400)
	}
	timestamp := r.Header.Get("X-Webhook-Timestamp")
	eventID := strings.TrimSpace(r.Header.Get("X-Webhook-Event-Id"))
	topic := strings.TrimSpace(r.Header.Get("X-Webhook-Topic"))
	signature := strings.TrimPrefix(r.Header.Get("X-Webhook-Signature"), "sha256=")
	if timestamp == "" || eventID == "" || topic == "" || signature == "" || len(eventID) > 120 {
		return web.Abort(400)
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return web.Abort(400)
	}
	if delta := time.Since(time.Unix(seconds, 0)); delta > 5*time.Minute || delta < -5*time.Minute {
		return web.Abort(401)
	}
	token, err := db.Table("starter_api_tokens").Where("id", "=", tokenID).Where("purpose", "=", "webhook").First[models.APIToken](r)
	if err != nil {
		return web.Abort(404)
	}
	if token.RevokedAt != nil || token.ExpiresAt.Before(time.Now().UTC()) {
		return web.Abort(401)
	}
	secret, err := crypt.DecryptString(r, token.SigningSecret)
	if err != nil || secret == "" {
		return web.Abort(401)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "." + string(body)))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return web.Abort(401)
	}
	err = tenant.WithDBTenant(r, token.OrganizationID, func(txCtx context.Context) error {
		return db.Table("starter_webhook_inbox").Insert(txCtx, db.Values{
			"organization_id": token.OrganizationID, "token_id": token.ID, "event_id": eventID,
			"topic": topic, "event": topic, "payload": string(body), "signature": signature,
			"received_at": time.Now().UTC(), "created_at": time.Now().UTC(),
		})
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abort(409)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"status": "accepted"}).WithStatus(202)
}

type webhookEndpointForm struct {
	URL string `json:"url"`
}

func RegisterWebhook(r *web.Request) *web.Response {
	if !Capabilities()["webhooks"] {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	if err := Require(r, user.ID, "enterprise.manage"); err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[webhookEndpointForm]()
	if err != nil {
		return web.Fail(err)
	}
	parsed, err := url.Parse(strings.TrimSpace(form.URL))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || len(form.URL) > 512 {
		return web.Invalid("url", "Enter a valid http or https URL.")
	}
	secret := randomToken()
	encrypted, err := crypt.EncryptString(r, secret)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("starter_webhook_endpoints").InsertGetID(r, db.Values{
		"organization_id": TenantID(r), "url": strings.TrimSpace(form.URL), "secret": encrypted,
		"active": true, "created_at": time.Now().UTC(), "updated_at": time.Now().UTC(),
	}); err != nil {
		return web.Fail(err)
	}
	r.Session().Flash("webhook_secret", secret)
	r.Session().Flash("webhook_notice", "Endpoint registered. Copy the signing secret now; it is shown once.")
	_ = Audit(r, user.ID, "webhook.endpoint.create", "webhook_endpoint", 0, "success", `{}`)
	Flash(r, "Webhook endpoint registered.")
	return web.Back()
}

func DeleteWebhook(r *web.Request) *web.Response {
	if !Capabilities()["webhooks"] {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	if err := Require(r, user.ID, "enterprise.manage"); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("endpoint")
	if err != nil {
		return web.Fail(err)
	}
	endpoint, err := db.Table("starter_webhook_endpoints").Find[models.WebhookEndpoint](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if TenantID(r) != 0 && endpoint.OrganizationID != TenantID(r) {
		return web.Abort(404)
	}
	if _, err := db.Table("starter_webhook_endpoints").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, user.ID, "webhook.endpoint.delete", "webhook_endpoint", id, "success", `{}`)
	Flash(r, "Webhook endpoint removed.")
	return web.Back()
}

// DispatchWebhook queues one signed delivery per active endpoint in the
// organization. It is safe to call when no endpoint is configured.
func DispatchWebhook(ctx context.Context, organizationID int64, topic string, payload map[string]any) error {
	if !Capabilities()["webhooks"] {
		return nil
	}
	endpoints, err := db.Table("starter_webhook_endpoints").
		Where("organization_id", "=", organizationID).
		Where("active", "=", true).
		Get[models.WebhookEndpoint](ctx)
	if err != nil {
		return err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	for _, endpoint := range endpoints {
		deliveryID, err := db.Table("starter_webhook_deliveries").InsertGetID(ctx, db.Values{
			"endpoint_id": endpoint.ID, "organization_id": organizationID, "event_id": newID(),
			"topic": topic, "payload": string(body), "status": "pending", "attempts": int(0),
			"last_error": "", "created_at": time.Now().UTC(),
		})
		if err != nil {
			return err
		}
		if _, err := queue.Dispatch(ctx, jobs.DeliverWebhook{DeliveryID: deliveryID, OrganizationID: organizationID}); err != nil {
			return err
		}
	}
	return nil
}
