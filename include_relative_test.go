package playbook

import (
	"testing"
)

func TestRoleTaskIncludeResolvesRelativeToRoleFile(t *testing.T) {
	for _, directive := range []string{"import_tasks", "include_tasks", "ansible.builtin.import_tasks"} {
		t.Run(directive, func(t *testing.T) {
			dir := t.TempDir()
			writePlaybookFile(t, dir, "roles/base/tasks/ubuntu.yml", `
- name: role-included task
  debug: {}
`)
			writePlaybookFile(t, dir, "roles/base/tasks/main.yml", `
- name: Import tasks
  block:
    - `+directive+`: ubuntu.yml
`)
			pbPath := writePlaybookFile(t, dir, "site.yml", `
- hosts: all
  roles:
    - base
`)
			pb, err := ParseFile(pbPath)
			if err != nil {
				t.Fatalf("ParseFile: %v", err)
			}
			if len(pb) != 1 || len(pb[0].Tasks) != 1 {
				t.Fatalf("unexpected play/task shape: %+v", pb)
			}
			role := pb[0].Tasks[0]
			if len(role.Block) != 1 || len(role.Block[0].Block) != 1 ||
				len(role.Block[0].Block[0].Block) != 1 {
				t.Fatalf("role include not spliced: %+v", role)
			}
			if got := role.Block[0].Block[0].Block[0].Name; got != "role-included task" {
				t.Fatalf("included task name = %q, want role-included task", got)
			}
		})
	}
}

func TestNestedIncludeResolvesRelativeToIncludingFile(t *testing.T) {
	dir := t.TempDir()
	writePlaybookFile(t, dir, "roles/base/tasks/sub/leaf.yml", `
- name: leaf task
  debug: {}
`)
	writePlaybookFile(t, dir, "roles/base/tasks/sub/mid.yml", `
- name: from mid
  import_tasks: leaf.yml
`)
	writePlaybookFile(t, dir, "roles/base/tasks/main.yml", `
- name: from main
  import_tasks: sub/mid.yml
`)
	pbPath := writePlaybookFile(t, dir, "site.yml", `
- hosts: all
  roles:
    - base
`)
	pb, err := ParseFile(pbPath)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	// play -> role block -> include block -> included block -> leaf
	role := pb[0].Tasks[0]
	leaf := role.Block[0].Block[0].Block[0]
	if leaf.Name != "leaf task" {
		t.Fatalf("nested include resolved to %+v, want leaf task", leaf)
	}
}

func TestRoleTaskCanIncludeRoleFromPlaybookRoles(t *testing.T) {
	dir := t.TempDir()
	writePlaybookFile(t, dir, "roles/other/tasks/main.yml", `
- name: other role task
  debug: {}
`)
	writePlaybookFile(t, dir, "roles/base/tasks/main.yml", `
- name: bring in other
  include_role:
    name: other
`)
	pbPath := writePlaybookFile(t, dir, "site.yml", `
- hosts: all
  roles:
    - base
`)
	pb, err := ParseFile(pbPath)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	other := pb[0].Tasks[0].Block[0].Block[0]
	if other.Name != "other role task" {
		t.Fatalf("include_role from role task resolved wrong: %+v", other)
	}
}
