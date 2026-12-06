package jobs

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/models"
	"app/tenant"
)

const maxWebhookAttempts = 5

// DeliverWebhook sends one signed delivery and retries with exponential
// backoff. The receiver verifies X-Webhook-Signature over
// timestamp + "." + raw body.
type DeliverWebhook struct {
	DeliveryID     int64
	OrganizationID int64
}

func (j DeliverWebhook) Handle(ctx context.Context) error {
	return tenant.WithDBTenant(ctx, j.OrganizationID, j.handle)
}

func (j DeliverWebhook) handle(ctx context.Context) error {
	delivery, err := db.Table("starter_webhook_deliveries").Find[models.WebhookDelivery](ctx, j.DeliveryID)
	if err != nil {
		return nil // deleted endpoint or delivery; nothing to retry
	}
	if delivery.Status == "delivered" {
		return nil
	}
	endpoint, err := db.Table("starter_webhook_endpoints").Find[models.WebhookEndpoint](ctx, delivery.EndpointID)
	if err != nil || !endpoint.Active {
		return j.finish(ctx, delivery, "failed", "endpoint inactive or missing")
	}
	secret, err := crypt.DecryptString(ctx, endpoint.Secret)
	if err != nil || secret == "" {
		return j.finish(ctx, delivery, "failed", "signing secret unavailable")
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "." + delivery.Payload))
	signature := hex.EncodeToString(mac.Sum(nil))
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.URL, bytes.NewReader([]byte(delivery.Payload)))
	if err != nil {
		return j.retry(ctx, delivery, err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Webhook-Timestamp", timestamp)
	request.Header.Set("X-Webhook-Event-Id", delivery.EventID)
	request.Header.Set("X-Webhook-Topic", delivery.Topic)
	request.Header.Set("X-Webhook-Signature", "sha256="+signature)
	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return j.retry(ctx, delivery, err)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1<<20))
	_ = response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return j.retry(ctx, delivery, fmt.Errorf("receiver returned %s", response.Status))
	}
	now := time.Now().UTC()
	_, err = db.Table("starter_webhook_deliveries").Where("id", "=", delivery.ID).Update(ctx, db.Values{
		"status": "delivered", "attempts": delivery.Attempts + 1,
		"delivered_at": now, "next_attempt_at": nil, "last_error": "",
	})
	return err
}

func (j DeliverWebhook) retry(ctx context.Context, delivery models.WebhookDelivery, cause error) error {
	attempts := delivery.Attempts + 1
	if attempts >= maxWebhookAttempts {
		return j.finish(ctx, delivery, "failed", cause.Error())
	}
	backoff := time.Duration(1<<attempts) * time.Minute
	next := time.Now().UTC().Add(backoff)
	if _, err := db.Table("starter_webhook_deliveries").Where("id", "=", delivery.ID).Update(ctx, db.Values{
		"status": "pending", "attempts": attempts, "next_attempt_at": next, "last_error": cause.Error(),
	}); err != nil {
		return err
	}
	return queue.Release(backoff)
}

func (j DeliverWebhook) finish(ctx context.Context, delivery models.WebhookDelivery, status, reason string) error {
	_, err := db.Table("starter_webhook_deliveries").Where("id", "=", delivery.ID).Update(ctx, db.Values{
		"status": status, "attempts": delivery.Attempts + 1, "last_error": reason, "next_attempt_at": nil,
	})
	return err
}
