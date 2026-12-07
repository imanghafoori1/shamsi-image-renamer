package exif

import (
	. "renamer/file"
	. "renamer/jalali"
)

func ReadExifToolMeta(file FilePath) (Jalali, string, string, error) {
	return readExifToolMeta(file)
}

func EnsureExifTool() (string, error) {
	return ensureExifTool()
}

func CleanupExifTool() {
	cleanupExifTool()
}
