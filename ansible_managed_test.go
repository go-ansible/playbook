package playbook

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestTemplateInjectsAnsibleManaged(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "foo.j2")
	dest := filepath.Join(dir, "foo")
	if err := os.WriteFile(src, []byte("{{ ansible_managed | comment }}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rs, err := runPlaybookFile(t, dir, fmt.Sprintf(`
- hosts: all
  gather_facts: false
  tasks:
    - ansible.builtin.template:
        src: %s
        dest: %s
        mode: "0644"
`, src, dest))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rs {
		if r.Failed {
			t.Fatalf("template failed: %+v", r)
		}
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	// Measured against ansible-core 2.21.5.
	if want := "#\n# Ansible managed\n#\n"; string(got) != want {
		t.Errorf("rendered %q, want %q", got, want)
	}
}

func TestTemplateAnsibleManagedOverride(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "foo.j2")
	dest := filepath.Join(dir, "foo")
	if err := os.WriteFile(src, []byte("{{ ansible_managed | comment }}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rs, err := runPlaybookFile(t, dir, fmt.Sprintf(`
- hosts: all
  gather_facts: false
  vars:
    ansible_managed: custom managed
  tasks:
    - template:
        src: %s
        dest: %s
        mode: "0644"
`, src, dest))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rs {
		if r.Failed {
			t.Fatalf("template failed: %+v", r)
		}
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if want := "#\n# custom managed\n#\n"; string(got) != want {
		t.Errorf("rendered %q, want %q", got, want)
	}
}
