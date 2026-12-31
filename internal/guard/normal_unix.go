//go:build !windows

package guard

import "io/fs"

// normalFile says whether somebody can read a file like any other.
func normalFile(info fs.FileInfo) bool { return info.Mode().IsRegular() }

// leadsAway says whether a file only leads to another one.
func leadsAway(info fs.FileInfo) bool { return info.Mode()&fs.ModeSymlink != 0 }
