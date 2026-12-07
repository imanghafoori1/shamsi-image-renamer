package namers

import (
	. "renamer/dirWalker"
	. "renamer/report"
	. "renamer/ui"
)

func Renamer(ops Options, Pr ProgressFunc) (work WorkFunc) {
	return renamer(ops, Pr)
}

func RemoveModelPrefixes(dirs Folders) (*Report, error) {
	return removeDecorations(dirs, true, false)
}

func RemoveDateSuffixes(dirs Folders) (*Report, error) {
	return removeDecorations(dirs, false, true)
}
