package interactive

import (
	"fmt"

	"github.com/mattn/go-runewidth"
	"github.com/viktomas/godu/files"
)

// Line represents row of text in folder UI contains info about subfile
type Line struct {
	Text      []rune
	IsMarked  bool
	IsDir     bool
	NameStart int
}

// Status contain info about size of all files in current godu instance
// and size of the files marked by user
type Status struct {
	Total    string
	Selected string
}

type ReportOptions struct {
	Icons bool
}

// ReportStatus reads through the folder structure and produces Status
func ReportStatus(file *files.File, markedFiles *map[*files.File]struct{}) Status {
	parent := file
	for parent.Parent != nil {
		parent = parent.Parent
	}
	var selected int64
	for f := range *markedFiles {
		if !parentMarked(f, markedFiles) {
			selected += f.Size
		}
	}
	return Status{
		Total:    fmt.Sprintf("Total size: %s", formatBytes(parent.Size)),
		Selected: fmt.Sprintf("Selected size: %s", formatBytes(selected)),
	}
}

func parentMarked(file *files.File, markedFiles *map[*files.File]struct{}) bool {
	parent := file
	for parent.Parent != nil {
		_, found := (*markedFiles)[parent.Parent]
		if found {
			return true
		}
		parent = parent.Parent
	}
	return false
}

// ReportFolder converts all subfiles into UI lines
func ReportFolder(folder *files.File, markedFiles map[*files.File]struct{}) []Line {
	return ReportFolderWithOptions(folder, markedFiles, ReportOptions{})
}

// ReportFolderWithOptions converts all subfiles into UI lines
func ReportFolderWithOptions(folder *files.File, markedFiles map[*files.File]struct{}, options ReportOptions) []Line {
	report := make([]Line, len(folder.Files))
	for index, file := range folder.Files {
		name := file.Name
		if file.IsDir {
			name = name + "/"
		}
		marking := " "
		_, isMarked := markedFiles[file]
		if isMarked {
			marking = "*"
		}
		prefix := fmt.Sprintf("%s%s ", marking, formatBytes(file.Size))
		if options.Icons {
			prefix = fmt.Sprintf("%s%s ", prefix, iconForFile(file))
		}
		report[index] = Line{
			Text:      []rune(prefix + name),
			IsMarked:  isMarked,
			IsDir:     file.IsDir,
			NameStart: runewidth.StringWidth(prefix),
		}
	}
	return report
}

func formatBytes(bytesInt int64) string {
	bytes := float32(bytesInt)
	var unit string
	var amount float32
	switch {
	case files.PETABYTE <= bytes:
		unit = "P"
		amount = bytes / files.PETABYTE
	case files.TERABYTE <= bytes:
		unit = "T"
		amount = bytes / files.TERABYTE
	case files.GIGABYTE <= bytes:
		unit = "G"
		amount = bytes / files.GIGABYTE
	case files.MEGABYTE <= bytes:
		unit = "M"
		amount = bytes / files.MEGABYTE
	case files.KILOBYTE <= bytes:
		unit = "K"
		amount = bytes / files.KILOBYTE
	default:
		unit = "B"
		amount = bytes

	}
	return fmt.Sprintf("%4.0f%s", amount, unit)
}
