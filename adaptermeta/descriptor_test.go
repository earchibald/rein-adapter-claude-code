package adaptermeta

import "testing"

func TestDescriptorMetadata(t *testing.T) {
if ID != "coding-claude-code" {
t.Fatalf("ID = %q, want %q", ID, "coding-claude-code")
}
if Version != "0.1.0" {
t.Fatalf("Version = %q, want %q", Version, "0.1.0")
}
for _, capability := range []string{"patch.apply", "pull_request", "shell.exec"} {
if Capabilities[capability] != "true" {
t.Fatalf("Capabilities[%q] = %q, want %q", capability, Capabilities[capability], "true")
}
}
}
