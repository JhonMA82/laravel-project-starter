package upstream

import (
	"strconv"
	"time"
)

// Select returns source ids in declaration order, validating requested ids.
func (r *Repository) Select(ids []string) ([]string, error) {
	return r.orderedIDs(ids)
}

func (r *Repository) mappingsFor(id string) []Mapping {
	out := []Mapping{}
	for _, mapping := range r.Mappings {
		if mapping.Source == id {
			out = append(out, mapping)
		}
	}
	return out
}

func (r *Repository) compatible(source Source) bool {
	if source.CompatibleWith == "" {
		return true
	}
	version := r.frameworkVersion()
	return version != "" && Satisfies(version, source.CompatibleWith)
}

func (r *Repository) incompatibleDetail(source Source) string {
	return "requires Laravel Rust " + source.CompatibleWith + "; lock has " + r.frameworkVersion()
}

// Status is an offline view of the lock and local mapped files.
func (r *Repository) Status(ids []string) ([]SourceState, error) {
	selected, err := r.Select(ids)
	if err != nil {
		return nil, err
	}
	states := []SourceState{}
	for _, id := range selected {
		source := r.Sources[id]
		locked := r.lockValue(source)
		entry, tracked := r.Lock.Sources[id]
		state := SourceState{Source: source, Status: "untracked", Current: locked, Locked: locked, Compatible: r.compatible(source)}
		if tracked {
			state.Status = "locked"
			state.RecordedAt = entry.RecordedAt
			state.CheckedAt = entry.CheckedAt
		}
		if mappings := r.mappingsFor(id); len(mappings) > 0 && locked != "" {
			cache := NewCache(r.Root, source)
			if cache.HasCommit(locked) {
				comparison, err := CompareSource(r, source, mappings, cache, locked, locked)
				if err != nil {
					state.Detail = "cannot inspect local changes: " + err.Error()
				} else {
					state.LicenseChanged = comparison.LicenseChanged
					changed := 0
					for _, item := range comparison.Items {
						if item.Status == StatusPreserve || item.Status == StatusAdapted || item.Status == StatusConflict || item.Status == StatusOwn {
							changed++
						}
					}
					if changed > 0 {
						state.Detail = plural(changed) + " local difference(s) on mapped files"
					} else {
						state.Detail = "no local differences on mapped files"
					}
				}
			} else {
				state.Detail = "cache not populated; run upstream check"
			}
		}
		if !state.Compatible {
			state.Status = "incompatible"
			state.Detail = r.incompatibleDetail(source)
		}
		if entry.RecordedAt != "" {
			if state.Detail == "" {
				state.Detail = "recorded " + entry.RecordedAt
			} else {
				state.Detail += "; recorded " + entry.RecordedAt
			}
		}
		states = append(states, state)
	}
	return states, nil
}

func plural(count int) string { return strconv.Itoa(count) }

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	digits := []byte{}
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	if negative {
		return "-" + string(digits)
	}
	return string(digits)
}

// Check queries remotes and registries without writing anything.
func (r *Repository) Check(ids []string, timeout time.Duration) ([]SourceState, error) {
	selected, err := r.Select(ids)
	if err != nil {
		return nil, err
	}
	states := []SourceState{}
	for _, id := range selected {
		source := r.Sources[id]
		locked := r.lockValue(source)
		current := locked
		status := "unchanged"
		detail := ""
		switch source.Kind {
		case "git":
			if source.Track == "commit" {
				current = source.Ref
				status = "pinned"
				detail = "immutable commit; no remote lookup"
			} else {
				value, err := LsRemote(source.Repo, source.Ref, source.Track, timeout)
				if err != nil {
					status = "error"
					detail = err.Error()
				} else {
					current = value
					if value != locked {
						status = "update"
					}
				}
			}
		case "crate", "npm", "go":
			var value string
			var lookupErr error
			switch source.Kind {
			case "crate":
				value, lookupErr = LatestCrate(source.Package)
			case "npm":
				value, lookupErr = LatestNPM(source.Package)
			default:
				value, lookupErr = LatestGoModule(source.Package)
			}
			if lookupErr != nil {
				status = "error"
				detail = lookupErr.Error()
			} else {
				current = value
				if locked == "" {
					status = "untracked"
				} else if value != locked {
					status = "update"
				}
			}
		default:
			status = "reference"
			detail = "catalogue reference; no automatic synchronization"
		}
		compatible := r.compatible(source)
		if !compatible {
			status = "incompatible"
			detail = r.incompatibleDetail(source)
		}
		entry := r.Lock.Sources[id]
		states = append(states, SourceState{
			Source: source, Status: status, Current: current, Locked: locked, Detail: detail,
			Compatible: compatible, RecordedAt: entry.RecordedAt, CheckedAt: entry.CheckedAt,
		})
	}
	return states, nil
}

func (r *Repository) resolveTarget(source Source, override string, timeout time.Duration) (string, string) {
	if override != "" && source.Kind == "git" {
		return override, ""
	}
	if source.Kind != "git" {
		return r.lockValue(source), ""
	}
	if source.Track == "commit" {
		return source.Ref, ""
	}
	value, err := LsRemote(source.Repo, source.Ref, source.Track, timeout)
	if err != nil {
		return "", err.Error()
	}
	return value, ""
}

// Plan computes the comparison for every selected source.
func (r *Repository) Plan(ids []string, targetOverride string, timeout time.Duration) (*Resolution, error) {
	selected, err := r.Select(ids)
	if err != nil {
		return nil, err
	}
	resolution := newResolution()
	for _, id := range selected {
		source := r.Sources[id]
		mappings := r.mappingsFor(id)
		entry := r.Lock.Sources[id]
		state := SourceState{
			Source: source, Status: StatusUnchanged, Current: r.lockValue(source), Locked: r.lockValue(source),
			Compatible: r.compatible(source), RecordedAt: entry.RecordedAt, CheckedAt: entry.CheckedAt,
		}
		if source.Kind == "reference" {
			state.Status = StatusReference
			note := source.Note
			if note == "" {
				note = "catalogue reference"
			}
			if !state.Compatible {
				note += "; " + r.incompatibleDetail(source)
			}
			resolution.Plan.Items = append(resolution.Plan.Items, Item{source.ID, StatusReference, "", "", "reference", note, ""})
			resolution.States[id] = state
			resolution.Order = append(resolution.Order, id)
			continue
		}
		if !state.Compatible {
			state.Status = "incompatible"
			resolution.Plan.Items = append(resolution.Plan.Items, Item{source.ID, StatusBlocked, "", "", "dependency", r.incompatibleDetail(source), ""})
			resolution.States[id] = state
			resolution.Order = append(resolution.Order, id)
			continue
		}
		if len(mappings) == 0 {
			if source.Kind == "crate" || source.Kind == "npm" {
				resolution.Plan.Items = append(resolution.Plan.Items, Item{source.ID, StatusManual, "", "", source.Kind, "update through cargo/npm and its official lockfile", ""})
			}
			resolution.States[id] = state
			resolution.Order = append(resolution.Order, id)
			continue
		}
		target, errorDetail := r.resolveTarget(source, targetOverride, timeout)
		locked := r.lockValue(source)
		if errorDetail != "" {
			state.Status = "error"
			state.Detail = errorDetail
			resolution.Plan.Items = append(resolution.Plan.Items, Item{source.ID, StatusBlocked, "", "", "network", errorDetail, ""})
			resolution.States[id] = state
			resolution.Order = append(resolution.Order, id)
			continue
		}
		if locked == "" {
			locked = target
			state.Detail = "no lock entry; the first sync records the current revision"
		}
		cache := NewCache(r.Root, source)
		comparison, err := CompareSource(r, source, mappings, cache, locked, target)
		if err != nil {
			state.Status = "error"
			state.Detail = err.Error()
			resolution.Plan.Items = append(resolution.Plan.Items, Item{source.ID, StatusBlocked, "", "", "git", err.Error(), ""})
			resolution.States[id] = state
			resolution.Order = append(resolution.Order, id)
			continue
		}
		resolution.Comparisons[id] = comparison
		state.LicenseChanged = comparison.LicenseChanged
		resolution.Targets[id] = target
		resolution.Plan.Items = append(resolution.Plan.Items, comparison.Items...)
		for path, content := range comparison.Changes {
			resolution.Changes[path] = content
		}
		if target == locked {
			state.Status = StatusUnchanged
		} else {
			state.Status = "update"
			state.Current = target
		}
		resolution.States[id] = state
		resolution.Order = append(resolution.Order, id)
	}
	return resolution, nil
}

// AdvanceLock records accepted revisions when the plan has no dirty source.
func (r *Repository) AdvanceLock(resolution *Resolution) (bool, error) {
	hasDirty := len(resolution.Plan.Conflicts()) > 0 || len(resolution.Plan.Blocked()) > 0
	if hasDirty && !r.advanceLockOnPartial() {
		return false, nil
	}
	dirtySources := map[string]bool{}
	for _, item := range resolution.Plan.Items {
		if item.Status == StatusConflict || item.Status == StatusBlocked {
			dirtySources[item.Source] = true
		}
	}
	changed := false
	for _, id := range resolution.Order {
		source := r.Sources[id]
		if dirtySources[id] || source.Kind != "git" || len(r.mappingsFor(id)) == 0 {
			continue
		}
		target := resolution.Targets[id]
		if target == "" {
			continue
		}
		comparison, hasComparison := resolution.Comparisons[id]
		entry := r.Lock.Sources[id]
		licenseSHA := ""
		if hasComparison {
			licenseSHA = comparison.LicenseSHA256
		}
		if entry.Ref == source.Ref && entry.Resolved == target && (licenseSHA == "" || entry.LicenseSHA256 == licenseSHA) {
			continue
		}
		entry.Ref = source.Ref
		entry.Resolved = target
		entry.RecordedAt = NowISO()
		entry.CheckedAt = NowISO()
		if licenseSHA != "" {
			entry.LicenseSHA256 = licenseSHA
		}
		r.Lock.Sources[id] = entry
		changed = true
	}
	if changed {
		if err := r.SaveLock(); err != nil {
			return false, err
		}
	}
	return changed, nil
}
