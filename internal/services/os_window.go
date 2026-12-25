package services

import (
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/rs/zerolog/log"
)

// Open folder in window explorer.
//
// If current os is not window, then this function
// will show error dialog instead of open folder.
func (s *ComicService) OpenFolder(path string) {
	// Reject non-window OS
	if runtime.GOOS != `windows` {
		log.Warn().Msg("Open folder feature is not supported in non-windows OS.")

		if s.app == nil {
			log.Error().Msg("wails application was not provided. No dialog can show")
			return
		}

		s.app.Dialog.
			Error().
			SetTitle("OS not supported").
			SetMessage("Open folder feature is not supported in non-windows OS.").
			Show()

		return
	}

	// Run command to open folder
	cmd := exec.Command(`explorer`, path)
	cmd.Run()
}

// revealInExplorer opens Windows File Explorer and selects the target file or folder.
//
// If current os is not window, then this function
// will show error dialog instead of revealing the path.
func (s *ComicService) revealInExplorer(path string) {
	// Reject non-window OS
	if runtime.GOOS != `windows` {
		log.Warn().Msg("Reveal in explorer feature is not supported in non-windows OS.")

		if s.app == nil {
			log.Error().Msg("wails application was not provided. No dialog can show")
			return
		}

		s.app.Dialog.
			Error().
			SetTitle("OS not supported").
			SetMessage("Reveal in explorer feature is not supported in non-windows OS.").
			Show()

		return
	}

	// Run command to reveal and select target in explorer
	cmd := exec.Command(`explorer`, `/select,`, filepath.Clean(path))
	cmd.Run()
}

// RevealDatabaseFile opens Windows File Explorer and selects the database file.
func (s *ComicService) RevealDatabaseFile() {
	if s.DBPath == "" {
		panic("no database path specified")
	}
	s.revealInExplorer(s.DBPath)
}
