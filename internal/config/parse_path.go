package config

import "path/filepath"

// Convert relative path to absolute path.
// If path passed is empty string, then it perform nothing.
func parsePath(relativePath string) (absPath string, err error) {
	if relativePath == "" {
		return "", nil
	}

	return filepath.Abs(relativePath)
}

// Parse all path in config struct to absolute path.
func (cfg *ProgramConfig) parse() error {
	var err error

	cfg.Preference.ExportDir, err = parsePath(cfg.Preference.ExportDir)
	if err != nil {
		return err
	}

	cfg.Preference.ComicDir, err = parsePath(cfg.Preference.ComicDir)
	if err != nil {
		return err
	}

	cfg.TrashBin.Path, err = parsePath(cfg.TrashBin.Path)
	if err != nil {
		return err
	}

	cfg.Database.Path, err = parsePath(cfg.Database.Path)
	if err != nil {
		return err
	}

	cfg.LogConfig.File.Path, err = parsePath(cfg.LogConfig.File.Path)
	return err
}
