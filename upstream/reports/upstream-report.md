# Upstream report

## Sources

| Source | Category | Kind | Locked | Current | Status |
| --- | --- | --- | --- | --- | --- |
| laravel-skeleton | B | git | `af5a71e6cc376e17101377af2498388d3012c1b6` | `af5a71e6cc376e17101377af2498388d3012c1b6` | locked |
| laravel-framework | A | crate | `0.1.4` | `0.1.4` | locked |
| inertia-react | A | npm | `3.8.0` | `3.8.0` | locked |
| inertia-server | A | crate | `0.1.1` | `0.1.1` | locked |
| studio-admin-next | B | git | `57dba9d48237ea104a929942b98fbe9a199e6cdc` | `57dba9d48237ea104a929942b98fbe9a199e6cdc` | locked |
| studio-admin-tanstack | C | reference | `868b59e5bab6beec29c7a5841261099250cd5604` | `868b59e5bab6beec29c7a5841261099250cd5604` | locked |
| spatie-permission | C | reference | `0.1.1` | `0.1.1` | incompatible |

## Plan

### safe (0)

_None._

### preserve (61)

| Source | Status | Local path | Reason |
| --- | --- | --- | --- |
| laravel-skeleton | preserve | `templates/base/src/app.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/src/config/database.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/src/http/middleware/handle_inertia_requests.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/src/http/middleware/mod.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/src/http/mod.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/src/lib.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/src/models/user.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/src/routes/api.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/src/routes/channels.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/src/routes/web.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/src/testing.rs` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/resources/views/app.html` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/resources/js/app.tsx` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/resources/js/pages/Error.tsx` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/resources/css/app.css` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/Cargo.toml` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/tsconfig.json` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/vite.config.ts` | local adaptation; upstream unchanged |
| laravel-skeleton | preserve | `templates/base/AGENTS.md` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/alert-dialog.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/alert.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/avatar.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/badge.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/breadcrumb.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/button.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/calendar.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/card.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/checkbox.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/collapsible.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/command.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/dialog.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/dropdown-menu.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/empty.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/field.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/input-group.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/input.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/item.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/label.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/pagination.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/popover.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/progress.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/scroll-area.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/select.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/separator.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/sheet.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/sidebar.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/skeleton.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/switch.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/table.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/tabs.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/textarea.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/components/ui/tooltip.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/js/lib/utils.ts` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/css/presets/brutalist.css` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/css/presets/soft-pop.css` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `templates/base/resources/css/presets/tangerine.css` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `profiles/examples/resources/js/styles/flag-icons/flags.css` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `profiles/examples/resources/js/components/app-logo.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `profiles/examples/resources/js/components/date-range-picker.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `profiles/examples/resources/js/components/simple-icon.tsx` | local adaptation; upstream unchanged |
| studio-admin-next | preserve | `profiles/examples/resources/js/components/calendar/event-calendar-views.tsx` | local adaptation; upstream unchanged |

### conflict (0)

_None._

### blocked (0)

_None._

### manual (3)

| Source | Status | Local path | Reason |
| --- | --- | --- | --- |
| laravel-framework | manual | `—` | update through cargo/npm and its official lockfile |
| inertia-react | manual | `—` | update through cargo/npm and its official lockfile |
| inertia-server | manual | `—` | update through cargo/npm and its official lockfile |

### reference (2)

| Source | Status | Local path | Reason |
| --- | --- | --- | --- |
| studio-admin-tanstack | reference | `—` | Comparison reference for TanStack variants; no code is synchronized. |
| spatie-permission | reference | `—` | Published ports pin laravel-rust =0.1.0; incompatible with the starter's 0.1.4 until upstream releases a compatible version.; requires Laravel Rust =0.1.0 |
