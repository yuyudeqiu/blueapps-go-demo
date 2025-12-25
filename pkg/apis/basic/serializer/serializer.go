// Package serializer ...
package serializer

import (
	"bk.tencent.com/golang-demo/pkg/common/probe"
	"bk.tencent.com/golang-demo/pkg/i18n"
)

// HealthzResponse ...
type HealthzResponse struct {
	Time    string         `json:"time"`
	Healthy bool           `json:"healthy"`
	Fatal   bool           `json:"fatal"`
	Results []probe.Result `json:"results"`
}

// VersionResponse ...
type VersionResponse struct {
	Version     string `json:"version"`
	GitCommit   string `json:"gitCommit"`
	BuildTime   string `json:"buildTime"`
	TmplVersion string `json:"tmplVersion"`
	GoVersion   string `json:"goVersion"`
}

// LanguageRequest ...
type LanguageRequest struct {
	Lang i18n.Lang `json:"lang"`
}
