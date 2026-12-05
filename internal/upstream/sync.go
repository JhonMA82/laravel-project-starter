package upstream

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SyncError reports a failed apply after rollback (or a rollback failure).
type SyncError struct{ Message string }

func (e *SyncError) Error() string { return e.Message }

// Apply writes or removes the safe changes of a plan. It backs up every
// touched file under .starter-cache and restores them if any write fails.
// dryRun only reports what would happen.
func (r *Repository) Apply(resolution *Resolution, dryRun bool) (ApplyResult, error) {
	result := ApplyResult{Written: []string{}, Removed: []string{}, Skipped: []Item{}, Conflicts: resolution.Plan.Conflicts(), Blocked: resolution.Plan.Blocked()}
	for _, item := range resolution.Plan.Items {
		switch item.Status {
		case StatusPreserve, StatusAdapted, StatusOwn, StatusManual, StatusReference, StatusGenerated:
			result.Skipped = append(result.Skipped, item)
		}
	}
	blockedSources := map[string]bool{}
	for _, item := range resolution.Plan.Blocked() {
		blockedSources[item.Source] = true
	}
	ordered := []Item{}
	for _, item := range resolution.Plan.Items {
		if !item.writable() {
			continue
		}
		if _, ok := resolution.Changes[item.Local]; !ok {
			continue
		}
		if blockedSources[item.Source] {
			result.Skipped = append(result.Skipped, item)
			continue
		}
		ordered = append(ordered, item)
	}
	if len(ordered) == 0 {
		return result, nil
	}
	if dryRun {
		for _, item := range ordered {
			if resolution.Changes[item.Local] == nil {
				result.Removed = append(result.Removed, item.Local)
			} else {
				result.Written = append(result.Written, item.Local)
			}
		}
		return result, nil
	}

	backupRelative := filepath.ToSlash(filepath.Join(".starter-cache", "upstream", "backups", time.Now().UTC().Format("20060102T150405Z")))
	type backup struct {
		destination string
		previous    []byte
		existed     bool
	}
	backups := []backup{}
	rollback := func() []string {
		errors := []string{}
		for index := len(backups) - 1; index >= 0; index-- {
			b := backups[index]
			if !b.existed {
				if err := os.Remove(b.destination); err != nil && !os.IsNotExist(err) {
					errors = append(errors, fmt.Sprintf("%s: %v", b.destination, err))
				}
				continue
			}
			if err := atomicWrite(b.destination, b.previous); err != nil {
				errors = append(errors, fmt.Sprintf("%s: %v", b.destination, err))
			}
		}
		return errors
	}

	for _, item := range ordered {
		destination, err := SafeJoin(r.Root, item.Local)
		if err != nil {
			return result, &SyncError{Message: err.Error()}
		}
		previous := []byte(nil)
		existed := false
		if info, statErr := os.Lstat(destination); statErr == nil && info.Mode().IsRegular() {
			data, readErr := os.ReadFile(destination)
			if readErr != nil {
				return result, &SyncError{Message: readErr.Error()}
			}
			previous = data
			existed = true
		}
		backupPath, err := SafeJoin(r.Root, filepath.ToSlash(filepath.Join(backupRelative, item.Local)))
		if err != nil {
			return result, &SyncError{Message: err.Error()}
		}
		if existed {
			if err := os.MkdirAll(filepath.Dir(backupPath), 0o755); err != nil {
				return result, &SyncError{Message: err.Error()}
			}
			if err := os.WriteFile(backupPath, previous, 0o644); err != nil {
				return result, &SyncError{Message: err.Error()}
			}
		} else if err := os.MkdirAll(filepath.Dir(backupPath), 0o755); err == nil {
			_ = os.WriteFile(backupPath+".absent", []byte{}, 0o644)
		}
		backups = append(backups, backup{destination: destination, previous: previous, existed: existed})

		content := resolution.Changes[item.Local]
		if content == nil {
			if err := os.Remove(destination); err != nil && !os.IsNotExist(err) {
				rollbackErrors := rollback()
				if len(rollbackErrors) > 0 {
					return result, &SyncError{Message: "apply failed and rollback could not restore: " + strings.Join(rollbackErrors, "; ")}
				}
				return result, &SyncError{Message: "apply failed and was rolled back: " + err.Error()}
			}
			result.Removed = append(result.Removed, item.Local)
			continue
		}
		if err := atomicWrite(destination, content); err != nil {
			rollbackErrors := rollback()
			if len(rollbackErrors) > 0 {
				return result, &SyncError{Message: "apply failed and rollback could not restore: " + strings.Join(rollbackErrors, "; ")}
			}
			return result, &SyncError{Message: "apply failed and was rolled back: " + err.Error()}
		}
		result.Written = append(result.Written, item.Local)
	}
	return result, nil
}

func atomicWrite(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".upstream-")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Chmod(mode); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
