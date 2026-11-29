package dateprov

import (
	"github.com/dark-person/comicinfo-parser/internal/comicinfo"
	"github.com/dark-person/comicinfo-parser/internal/dataprovider"
)

// Comicinfo data provider that use some temporary file to fill comicinfo date details.
type DateFileProvider struct {
	folderPath string // Folder path of comic, in absolute path
}

var _ dataprovider.DataProvider = (*DateFileProvider)(nil)

// Create a new date file provider that use date file in folder to fill comicinfo details.
// Folder path SHOULD be absolute path for precise scan.
func New(folderPath string) *DateFileProvider {
	return &DateFileProvider{folderPath: folderPath}
}

func (p *DateFileProvider) Fill(input *comicinfo.ComicInfo) (result *comicinfo.ComicInfo, err error) {
	// TODO: impl
	panic("unimplemented")
}
