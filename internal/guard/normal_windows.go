package guard

import (
	"io/fs"
	"syscall"
)

// normalFile says whether somebody can read a file like any other. Go calls each file in the folder of OneDrive
// irregular, also if its content is on the disk.
func normalFile(info fs.FileInfo) bool {
	return info.Mode().IsRegular() || info.Mode().Type() == fs.ModeIrregular && !isFolder(info) && info.Size() > 0
}

// leadsAway says whether a file only leads to another one. Windows has junctions, which are links to a folder, and
// empty files that start an app from the store.
func leadsAway(info fs.FileInfo) bool {
	return info.Mode()&fs.ModeSymlink != 0 || info.Mode().Type() == fs.ModeIrregular && (isFolder(info) || info.Size() == 0)
}

func isFolder(info fs.FileInfo) bool {
	about, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && about.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0
}
