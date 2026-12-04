package commands

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

var (
	resourceNamePattern = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	resourceKeyPattern  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

type resourceField struct {
	Name string
	Type string
	Enum []string
}

type MakeResource struct {
	Fields string
	Module string
	Force  bool
	DryRun bool
}

func (*MakeResource) Name() string { return "starter:make-resource" }
func (*MakeResource) Description() string {
	return "Generate a Studio Admin resource: model, migration, CRUD, page, route, navigation and test"
}

func (*MakeResource) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "name", Description: "Singular PascalCase resource name", Required: true}}
}

func (c *MakeResource) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.Fields, "fields", "name:string", "comma-separated name:type fields (string,email,text,integer,decimal,boolean,date,datetime,uuid,json,enum(a|b))")
	flags.StringVar(&c.Module, "module", "", "optional module prefix for table and route")
	flags.BoolVar(&c.Force, "force", false, "overwrite existing generated files")
	flags.BoolVar(&c.DryRun, "dry-run", false, "show the files and patches without writing")
}

func (c *MakeResource) Run(_ context.Context, out *console.Console) error {
	if len(out.Args) == 0 {
		return fmt.Errorf("usage: laravel starter:make-resource <Name> --fields name:string,email:email")
	}
	name := out.Args[0]
	if !resourceNamePattern.MatchString(name) {
		return fmt.Errorf("resource name must be PascalCase ASCII, e.g. Supplier")
	}
	module := strings.TrimSpace(strings.ToLower(c.Module))
	if module != "" && !resourceKeyPattern.MatchString(module) {
		return fmt.Errorf("module must be lowercase snake_case")
	}
	fields, err := parseFields(c.Fields)
	if err != nil {
		return err
	}
	singular := snake(name)
	plural := pluralize(singular)
	pluralPascal := pascal(plural)
	table := plural
	if module != "" {
		table = module + "_" + plural
	}
	basePath := "/" + plural
	if module != "" {
		basePath = "/" + module + "/" + plural
	}
	permission := "resources." + table + ".manage"
	root := config.Root()
	migrationNumber := 6
	migrationName := fmt.Sprintf("%04d_01_01_000000_create_%s", migrationNumber, table)
	for {
		if _, err := os.Stat(filepath.Join(root, "database", "migrations", migrationName+".go")); os.IsNotExist(err) {
			break
		}
		migrationNumber++
		migrationName = fmt.Sprintf("%04d_01_01_000000_create_%s", migrationNumber, table)
	}
	files := map[string]string{
		"models/" + singular + ".go":                          modelSource(name, table, fields),
		"database/migrations/" + migrationName + ".go":        migrationSource(name, table, fields),
		"starter/" + plural + ".go":                           handlerSource(name, pluralPascal, table, basePath, permission, fields),
		"resources/js/pages/Starter/" + pluralPascal + ".tsx": pageSource(name, pluralPascal, basePath, fields),
		"tests/feature/" + plural + "_generated_test.go":      testSource(name, pluralPascal, basePath, table, permission, fields),
	}
	for path, content := range files {
		absolute := filepath.Join(root, filepath.FromSlash(path))
		if _, err := os.Stat(absolute); err == nil && !c.Force {
			return fmt.Errorf("%s already exists; pass --force to overwrite", path)
		}
		if !c.DryRun {
			if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(absolute, []byte(content), 0o644); err != nil {
				return err
			}
		}
		out.Line("create " + path)
	}
	routePath := filepath.Join(root, "routes", "web.go")
	routeText, err := os.ReadFile(routePath)
	if err != nil {
		return err
	}
	routeLines := fmt.Sprintf(`		route.Get("%[1]s", starter.Show%[2]s)
		route.Post("%[1]s", starter.Store%[3]s)
		route.Patch("%[1]s/{%[4]s}", starter.Update%[3]s)
		route.Delete("%[1]s/{%[4]s}", starter.Delete%[3]s)`, basePath, pluralPascal, name, singular)
	if !strings.Contains(string(routeText), "starter.Show"+pluralPascal) {
		anchor := `route.Get("/components", starter.ShowComponents)`
		if !strings.Contains(string(routeText), anchor) {
			return fmt.Errorf("routes/web.go is missing the components route anchor")
		}
		if !c.DryRun {
			updated := strings.Replace(string(routeText), anchor, anchor+"\n"+routeLines, 1)
			if err := os.WriteFile(routePath, []byte(updated), 0o644); err != nil {
				return err
			}
		}
		out.Line("patch routes/web.go")
	}
	navPath := filepath.Join(root, "starter", "starter.go")
	navText, err := os.ReadFile(navPath)
	if err != nil {
		return err
	}
	navBlock := fmt.Sprintf(`	if has("%s") {
		items = append(items, map[string]string{"label": "%s", "href": "%s", "icon": "settings"})
	}
	// starter:pages`, permission, pluralPascal, basePath)
	if !strings.Contains(string(navText), `"href": "`+basePath+`"`) {
		if !strings.Contains(string(navText), "// starter:pages") {
			return fmt.Errorf("starter/starter.go is missing the // starter:pages marker")
		}
		if !c.DryRun {
			updated := strings.Replace(string(navText), "// starter:pages", navBlock, 1)
			if err := os.WriteFile(navPath, []byte(updated), 0o644); err != nil {
				return err
			}
		}
		out.Line("patch starter/starter.go")
	}
	if err := c.registerPermission(root, permission, out); err != nil {
		return err
	}
	if err := c.registerMigration(root, migrationName, "create"+pluralPascal, out); err != nil {
		return err
	}
	if c.DryRun {
		out.Info("dry run: no files were written")
	} else {
		out.Success("Resource " + pluralPascal + " created at " + basePath)
		out.Info("Run npm run build (or npm run dev) and go run . migrate.")
	}
	return nil
}

func (c *MakeResource) registerPermission(root, permission string, out *console.Console) error {
	path := filepath.Join(root, "starter", "generated_permissions.go")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		content := fmt.Sprintf(`package starter

var GeneratedPermissions = []string{
	"%s",
}

func init() {
	AllowedPermissions = append(AllowedPermissions, GeneratedPermissions...)
}
`, permission)
		if !c.DryRun {
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				return err
			}
		}
		out.Line("create starter/generated_permissions.go")
		return nil
	}
	if err != nil {
		return err
	}
	text := string(data)
	if strings.Contains(text, `"`+permission+`"`) {
		return nil
	}
	if strings.Contains(text, "[]string{}") {
		text = strings.Replace(text, "[]string{}", "[]string{\n\t\""+permission+"\",\n}", 1)
	} else {
		anchor := "var GeneratedPermissions = []string{"
		index := strings.Index(text, anchor)
		if index < 0 {
			return fmt.Errorf("starter/generated_permissions.go is missing its slice")
		}
		insert := index + len(anchor)
		text = text[:insert] + "\n\t\"" + permission + "\"," + text[insert:]
	}
	if !c.DryRun {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return err
		}
	}
	out.Line("patch starter/generated_permissions.go")
	return nil
}

func (c *MakeResource) registerMigration(root, migrationName, functionName string, out *console.Console) error {
	path := filepath.Join(root, "database", "migrations", "migrations.go")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if strings.Contains(string(data), migrationName) {
		return nil
	}
	index := strings.LastIndex(string(data), "}")
	if index < 0 {
		return fmt.Errorf("migrations.go has no closing brace")
	}
	line := fmt.Sprintf("\t{Name: %q, Run: %s},\n", migrationName, functionName)
	updated := string(data[:index]) + line + string(data[index:])
	if !c.DryRun {
		if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
			return err
		}
	}
	out.Line("patch database/migrations/migrations.go")
	return nil
}

func parseFields(value string) ([]resourceField, error) {
	parts := strings.Split(value, ",")
	fields := make([]resourceField, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, kind, ok := strings.Cut(part, ":")
		if !ok {
			kind = "string"
		}
		name = strings.TrimSpace(name)
		kind = strings.TrimSpace(kind)
		if !resourceKeyPattern.MatchString(name) || seen[name] {
			return nil, fmt.Errorf("invalid or duplicate field %q", name)
		}
		seen[name] = true
		field := resourceField{Name: name, Type: kind}
		if strings.HasPrefix(kind, "enum(") && strings.HasSuffix(kind, ")") {
			field.Type = "enum"
			field.Enum = strings.Split(strings.TrimSuffix(strings.TrimPrefix(kind, "enum("), ")"), "|")
			if len(field.Enum) == 0 {
				return nil, fmt.Errorf("enum %q needs at least one value", name)
			}
		}
		switch field.Type {
		case "string", "email", "text", "integer", "decimal", "boolean", "date", "datetime", "uuid", "json", "enum":
		default:
			return nil, fmt.Errorf("unsupported field type %q", kind)
		}
		fields = append(fields, field)
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("at least one field is required")
	}
	return fields, nil
}

func modelSource(name, table string, fields []resourceField) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package models\n\nimport \"time\"\n\n// %s is a generated Studio Admin resource.\ntype %s struct {\n\tID int64 `json:\"id\"`\n", name, name)
	for _, field := range fields {
		fmt.Fprintf(&b, "\t%s %s `json:\"%s\"`\n", pascal(field.Name), goType(field), field.Name)
	}
	fmt.Fprintf(&b, "\tCreatedAt time.Time `json:\"created_at\"`\n\tUpdatedAt time.Time `json:\"updated_at\"`\n}\n\nfunc (%s) TableName() string { return %q }\n", name, table)
	return b.String()
}

func migrationSource(name, table string, fields []resourceField) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package migrations\n\nimport (\n\t\"context\"\n\n\t\"go.laravel.com/schema\"\n)\n\nfunc create%s(ctx context.Context) error {\n\treturn schema.Create(ctx, %q, func(table *schema.Blueprint) {\n\t\ttable.ID()\n", pascal(pluralize(snake(name))), table)
	for _, field := range fields {
		fmt.Fprintf(&b, "\t\t%s\n", column(field))
	}
	b.WriteString("\t\ttable.Timestamps()\n\t})\n}\n")
	return b.String()
}

func handlerSource(name, pluralPascal, table, basePath, permission string, fields []resourceField) string {
	var b strings.Builder
	fmt.Fprintf(&b, `package starter

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

const %sPermission = %q

func Show%s(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if err := Require(r, user.ID, %sPermission); err != nil {
		return web.Fail(err)
	}
	rows, err := db.Table(%q).OrderByDesc("id").Limit(100).Get[models.%s](r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Starter/%s", inertia.Props{"rows": rows})
}

type %sForm struct {
`, snake(pluralPascal), permission, pluralPascal, snake(pluralPascal), table, name, pluralPascal, snake(name))
	for _, field := range fields {
		fmt.Fprintf(&b, "\t%s %s `json:\"%s\"`\n", pascal(field.Name), goType(field), field.Name)
	}
	fmt.Fprintf(&b, "}\n\nfunc Store%s(r *web.Request) *web.Response {\n\tuser := r.User[models.User]()\n\tif err := Require(r, user.ID, %sPermission); err != nil {\n\t\treturn web.Fail(err)\n\t}\n\tform, err := r.Bind[%sForm]()\n\tif err != nil {\n\t\treturn web.Fail(err)\n\t}\n", name, snake(pluralPascal), snake(name))
	b.WriteString(validation(fields))
	b.WriteString("\tvalues := db.Values{\n")
	for _, field := range fields {
		fmt.Fprintf(&b, "\t\t%q: form.%s,\n", field.Name, pascal(field.Name))
	}
	b.WriteString("\t\t\"created_at\": time.Now().UTC(),\n\t\t\"updated_at\": time.Now().UTC(),\n\t}\n")
	fmt.Fprintf(&b, "\tid, err := db.Table(%q).InsertGetID(r, values)\n\tif err != nil {\n\t\treturn web.Fail(err)\n\t}\n\t_ = Audit(r, user.ID, %q, %q, id, \"success\", `{}`)\n\tFlash(r, %q)\n\treturn web.Back()\n}\n\n", table, snake(name)+".create", snake(name), pascal(name)+" created.")
	fmt.Fprintf(&b, "func Update%s(r *web.Request) *web.Response {\n\tuser := r.User[models.User]()\n\tif err := Require(r, user.ID, %sPermission); err != nil {\n\t\treturn web.Fail(err)\n\t}\n\tid, err := r.PathInt(%q)\n\tif err != nil {\n\t\treturn web.Fail(err)\n\t}\n\tform, err := r.Bind[%sForm]()\n\tif err != nil {\n\t\treturn web.Fail(err)\n\t}\n", name, snake(pluralPascal), snake(name), snake(name))
	b.WriteString(validation(fields))
	b.WriteString("\tvalues := db.Values{\n")
	for _, field := range fields {
		fmt.Fprintf(&b, "\t\t%q: form.%s,\n", field.Name, pascal(field.Name))
	}
	b.WriteString("\t\t\"updated_at\": time.Now().UTC(),\n\t}\n")
	fmt.Fprintf(&b, "\tif _, err := db.Table(%q).Where(\"id\", \"=\", id).Update(r, values); err != nil {\n\t\treturn web.Fail(err)\n\t}\n\t_ = Audit(r, user.ID, %q, %q, id, \"success\", `{}`)\n\tFlash(r, %q)\n\treturn web.Back()\n}\n\n", table, snake(name)+".update", snake(name), pascal(name)+" updated.")
	fmt.Fprintf(&b, "func Delete%s(r *web.Request) *web.Response {\n\tuser := r.User[models.User]()\n\tif err := Require(r, user.ID, %sPermission); err != nil {\n\t\treturn web.Fail(err)\n\t}\n\tid, err := r.PathInt(%q)\n\tif err != nil {\n\t\treturn web.Fail(err)\n\t}\n\tif _, err := db.Table(%q).Where(\"id\", \"=\", id).Delete(r); err != nil {\n\t\treturn web.Fail(err)\n\t}\n\t_ = Audit(r, user.ID, %q, %q, id, \"success\", `{}`)\n\tFlash(r, %q)\n\treturn web.Back()\n}\n", name, snake(pluralPascal), snake(name), table, snake(name)+".delete", snake(name), pascal(name)+" deleted.")
	return b.String()
}

func validation(fields []resourceField) string {
	var b strings.Builder
	for _, field := range fields {
		access := "form." + pascal(field.Name)
		switch field.Type {
		case "string", "email", "text", "date", "datetime", "uuid", "json":
			fmt.Fprintf(&b, "\tif strings.TrimSpace(%s) == \"\" {\n\t\treturn web.Invalid(%q, %q)\n\t}\n", access, field.Name, "The "+field.Name+" is required.")
			if field.Type == "email" {
				fmt.Fprintf(&b, "\tif !strings.Contains(%s, \"@\") {\n\t\treturn web.Invalid(%q, %q)\n\t}\n", access, field.Name, "A valid "+field.Name+" is required.")
			}
		case "enum":
			values := make([]string, 0, len(field.Enum))
			for _, value := range field.Enum {
				values = append(values, fmt.Sprintf("%q", value))
			}
			fmt.Fprintf(&b, "\tvalid%s := false\n\tfor _, allowed := range []string{%s} {\n\t\tif %s == allowed { valid%s = true; break }\n\t}\n\tif !valid%s {\n\t\treturn web.Invalid(%q, %q)\n\t}\n", pascal(field.Name), strings.Join(values, ", "), access, pascal(field.Name), pascal(field.Name), field.Name, "The "+field.Name+" is not valid.")
		}
	}
	return b.String()
}

func pageSource(name, pluralPascal, basePath string, fields []resourceField) string {
	var b strings.Builder
	b.WriteString(`import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { DataTable, FormField, FormSection, PageContainer, PageHeader, ResourceForm } from '@/components/enterprise';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

`)
	fmt.Fprintf(&b, "type Row = { id: number; %s };\n\n", rowTypes(fields))
	fmt.Fprintf(&b, "export default function %s({ rows }: { rows: Row[] }) {\n\tconst { t } = useI18n();\n\tconst [editing, setEditing] = useState<Row | null>(null);\n\tconst form = useForm(%s);\n\n", pluralPascal, initialData(fields))
	fmt.Fprintf(&b, "\tfunction submit(event: React.FormEvent) {\n\t\tevent.preventDefault();\n\t\tif (editing) {\n\t\t\tform.patch(`%s/${editing.id}`, { onSuccess: () => { setEditing(null); form.reset(); } });\n\t\t} else {\n\t\t\tform.post('%s', { onSuccess: () => form.reset() });\n\t\t}\n\t}\n\n", basePath, basePath)
	fmt.Fprintf(&b, "\tfunction edit(row: Row) {\n\t\tsetEditing(row);\n\t\tform.setData(%s);\n\t}\n\n", editData(fields))
	fmt.Fprintf(&b, "\treturn (\n\t\t<AppShell title=\"%s\">\n\t\t\t<PageContainer>\n\t\t\t\t<PageHeader title={t('%s')} />\n\t\t\t\t<FormSection title={editing ? t('Edit %s') : t('New %s')}>\n\t\t\t\t\t<ResourceForm processing={form.processing} submit={editing ? t('Save') : t('Create')} onSubmit={submit}>\n", pluralPascal, pluralPascal, name, name)
	for _, field := range fields {
		fmt.Fprintf(&b, "\t\t\t\t\t\t<FormField id=\"%s\" label={t('%s')} error={form.errors.%s}>\n", field.Name, pascal(field.Name), field.Name)
		switch field.Type {
		case "boolean":
			fmt.Fprintf(&b, "\t\t\t\t\t\t\t<input id=\"%s\" type=\"checkbox\" checked={form.data.%s} onChange={(event) => form.setData('%s', event.target.checked)} />\n", field.Name, field.Name, field.Name)
		case "integer", "decimal":
			fmt.Fprintf(&b, "\t\t\t\t\t\t\t<Input id=\"%s\" type=\"number\" value={form.data.%s} onChange={(event) => form.setData('%s', Number(event.target.value))} />\n", field.Name, field.Name, field.Name)
		case "enum":
			fmt.Fprintf(&b, "\t\t\t\t\t\t\t<select id=\"%s\" className=\"rounded-md border bg-background px-3 py-2\" value={form.data.%s} onChange={(event) => form.setData('%s', event.target.value)}>\n", field.Name, field.Name, field.Name)
			for _, value := range field.Enum {
				fmt.Fprintf(&b, "\t\t\t\t\t\t\t\t<option value=\"%s\">%s</option>\n", value, value)
			}
			b.WriteString("\t\t\t\t\t\t\t</select>\n")
		case "date", "datetime":
			inputType := "date"
			if field.Type == "datetime" {
				inputType = "datetime-local"
			}
			fmt.Fprintf(&b, "\t\t\t\t\t\t\t<Input id=\"%s\" type=\"%s\" value={form.data.%s} onChange={(event) => form.setData('%s', event.target.value)} />\n", field.Name, inputType, field.Name, field.Name)
		case "email":
			fmt.Fprintf(&b, "\t\t\t\t\t\t\t<Input id=\"%s\" type=\"email\" value={form.data.%s} onChange={(event) => form.setData('%s', event.target.value)} />\n", field.Name, field.Name, field.Name)
		default:
			fmt.Fprintf(&b, "\t\t\t\t\t\t\t<Input id=\"%s\" value={form.data.%s} onChange={(event) => form.setData('%s', event.target.value)} />\n", field.Name, field.Name, field.Name)
		}
		b.WriteString("\t\t\t\t\t\t</FormField>\n")
	}
	b.WriteString("\t\t\t\t\t\t{editing && (\n\t\t\t\t\t\t\t<Button type=\"button\" variant=\"outline\" onClick={() => { setEditing(null); form.reset(); }}>{t('Cancel')}</Button>\n\t\t\t\t\t\t)}\n\t\t\t\t\t</ResourceForm>\n\t\t\t\t</FormSection>\n\t\t\t\t<DataTable\n\t\t\t\t\trows={rows}\n\t\t\t\t\tgetId={(row) => String(row.id)}\n\t\t\t\t\tcolumns={[\n")
	for _, field := range fields {
		render := "String(row." + field.Name + ")"
		if field.Type == "boolean" {
			render = "row." + field.Name + " ? t('Yes') : t('No')"
		}
		fmt.Fprintf(&b, "\t\t\t\t\t\t{ key: '%s', name: t('%s'), render: (row) => %s },\n", field.Name, pascal(field.Name), render)
	}
	fmt.Fprintf(&b, "\t\t\t\t\t\t{ key: 'actions', name: t('Actions'), render: (row) => (\n\t\t\t\t\t\t\t<div className=\"flex gap-2\">\n\t\t\t\t\t\t\t\t<Button size=\"sm\" variant=\"outline\" onClick={() => edit(row)}>{t('Edit')}</Button>\n\t\t\t\t\t\t\t\t<Button size=\"sm\" variant=\"destructive\" onClick={() => router.delete(`%s/${row.id}`)}>{t('Delete')}</Button>\n\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t) },\n\t\t\t\t\t]}\n\t\t\t\t/>\n\t\t\t</PageContainer>\n\t\t</AppShell>\n\t);\n}\n", basePath)
	return b.String()
}

func testSource(name, pluralPascal, basePath, table, permission string, fields []resourceField) string {
	var b strings.Builder
	fmt.Fprintf(&b, `package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/starter"
	"app/tests"
)

func Test%sResourceWorks(t *testing.T) {
	client := tests.New(t)
	if err := starter.EnsureAdmin(client.Context(), "Admin", "resource@example.com", "a-very-long-temporary-password"); err != nil {
		t.Fatalf("seed admin: %%v", err)
	}
	var admin models.User
	if err := db.Table("users").Where("email", "=", "resource@example.com").FirstInto(client.Context(), &admin); err != nil {
		t.Fatalf("admin: %%v", err)
	}
	adminClient := client.ActingAs(&admin)
	adminClient.WithoutRedirects().PostJSON("%s", map[string]any{%s}).AssertFound()
	count, err := db.Table(%q).Count(client.Context())
	if err != nil || count != 1 {
		t.Fatalf("rows = %%d, err = %%v", count, err)
	}
	_ = %q
}
`, pluralPascal, basePath, sampleData(fields), table, permission)
	return b.String()
}

func rowTypes(fields []resourceField) string {
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		parts = append(parts, fmt.Sprintf("%s: %s", field.Name, tsType(field)))
	}
	return strings.Join(parts, "; ")
}

func initialData(fields []resourceField) string {
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		value := "''"
		switch field.Type {
		case "integer", "decimal":
			value = "0"
		case "boolean":
			value = "false"
		case "enum":
			if len(field.Enum) > 0 {
				value = fmt.Sprintf("%q", field.Enum[0])
			}
		}
		parts = append(parts, fmt.Sprintf("%s: %s", field.Name, value))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func editData(fields []resourceField) string {
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		parts = append(parts, fmt.Sprintf("%s: row.%s", field.Name, field.Name))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func sampleData(fields []resourceField) string {
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		value := `"sample"`
		switch field.Type {
		case "email":
			value = `"sample@example.com"`
		case "integer":
			value = "1"
		case "decimal":
			value = "1.5"
		case "boolean":
			value = "true"
		case "date":
			value = `"2026-01-01"`
		case "datetime":
			value = `"2026-01-01T00:00:00Z"`
		case "enum":
			if len(field.Enum) > 0 {
				value = fmt.Sprintf("%q", field.Enum[0])
			}
		}
		parts = append(parts, fmt.Sprintf("%q: %s", field.Name, value))
	}
	return strings.Join(parts, ", ")
}

func goType(field resourceField) string {
	switch field.Type {
	case "integer":
		return "int64"
	case "decimal":
		return "float64"
	case "boolean":
		return "bool"
	default:
		return "string"
	}
}

func tsType(field resourceField) string {
	switch field.Type {
	case "integer", "decimal":
		return "number"
	case "boolean":
		return "boolean"
	default:
		return "string"
	}
}

func column(field resourceField) string {
	switch field.Type {
	case "text", "json":
		return fmt.Sprintf("table.Text(%q)", field.Name)
	case "integer":
		return fmt.Sprintf("table.BigInteger(%q)", field.Name)
	case "decimal":
		return fmt.Sprintf("table.Decimal(%q, 18, 4)", field.Name)
	case "boolean":
		return fmt.Sprintf("table.Boolean(%q)", field.Name)
	case "date":
		return fmt.Sprintf("table.Date(%q)", field.Name)
	case "datetime":
		return fmt.Sprintf("table.DateTime(%q)", field.Name)
	case "uuid":
		return fmt.Sprintf("table.String(%q).Length(36)", field.Name)
	default:
		return fmt.Sprintf("table.String(%q)", field.Name)
	}
}

func pascal(value string) string {
	parts := strings.Split(value, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "")
}

func snake(value string) string {
	var b strings.Builder
	for index, r := range value {
		if r >= 'A' && r <= 'Z' {
			if index > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func pluralize(value string) string {
	if strings.HasSuffix(value, "y") && len(value) > 1 {
		return value[:len(value)-1] + "ies"
	}
	if strings.HasSuffix(value, "s") {
		return value + "es"
	}
	return value + "s"
}
