package response

import codex "wf_codex"

type CodexModelsResponse struct {
	Models     []codex.Model `json:"models"`
	NextCursor *string       `json:"nextCursor"`
}
