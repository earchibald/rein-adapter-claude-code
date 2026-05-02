package adaptermeta

const (
ID               = "coding-claude-code"
Version          = "0.1.0"
Category         = "codingAgent"
DaemonAPIVersion = "rein.v1"
)

var Capabilities = map[string]string{
"patch.apply":  "true",
"pull_request": "true",
"shell.exec":   "true",
}
