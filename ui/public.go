package ui

import (
	. "renamer/dirWalker"
	. "renamer/report"
)

func RunUI(renamer renamerFunc, removeModelPrefixes, removeDateSuffixes removeFunc) {
	runUI(renamer, removeModelPrefixes, removeDateSuffixes)
}

type WorkFunc func() (*Report, error)

func GetDateFormats() []dateFormat {
	return dateFormats
}

type Options struct {
	Folders      Folders
	PrependModel bool
	AddTags      bool
	Format       dateFormat
}
