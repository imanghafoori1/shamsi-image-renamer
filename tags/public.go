package tags

import (
	. "renamer/file"
	. "renamer/jalali"
)

func AddNewTags(file FilePath, jala Jalali, cameraMake, cameraModel string) error {
	return addNewTags(file, jala, cameraMake, cameraModel)
}
