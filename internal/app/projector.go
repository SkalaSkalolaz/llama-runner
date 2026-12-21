package app

import "github.com/SkalaSkalolaz/llama-runner/internal/config"

// applyCLIProjector copies the run-level projector settings (CLI -mmproj /
// -mmproj-url, or the file fetched by -download-mmproj) into the catalog
// profile behind cfg.Alias. The router's INI preset is generated from
// cfg.Profiles, not from cfg, so a projector that lives only on cfg would
// never reach the launched model instance (the -restart path aside).
// CLI intent wins over the running profile's own value, matching the
// launcher-wide CLI > profile > file precedence.
//
// Profiles sharing the SAME model file inherit the projector when they have
// none of their own: the same GGUF needs the same mmproj. Profiles with a
// different model are never touched — a foreign projector would break their
// load.
func applyCLIProjector(cfg *config.Config) {
	if cfg == nil || (cfg.Mmproj == "" && cfg.MmprojURL == "") {
		return
	}
	if pc, ok := cfg.Profiles[cfg.Alias]; ok && pc != nil {
		if cfg.Mmproj != "" {
			pc.Mmproj = cfg.Mmproj
		}
		if cfg.MmprojURL != "" {
			pc.MmprojURL = cfg.MmprojURL
		}
	}
	for _, pc := range cfg.Profiles {
		if pc == nil || pc.Model != cfg.Model {
			continue
		}
		if pc.Mmproj == "" && pc.MmprojURL == "" {
			pc.Mmproj, pc.MmprojURL = cfg.Mmproj, cfg.MmprojURL
		}
	}
}
