package gitw

import (
	"regexp"
	"strings"

	"github.com/gookit/goutil/strutil"
)

// StatusPattern string. eg: master...origin/master
const StatusPattern = `^(\S+?)(?:\.{3}(?:([^/\s]+)/)?(\S+))?(?: \[.+])?$`

var statusRegex = regexp.MustCompile(StatusPattern)

// StatusInfo struct
//
// by run: git status -bs -u
type StatusInfo struct {
	// Branch current branch name.
	Branch string
	// UpRemote current upstream remote name.
	UpRemote string
	// UpBranch current upstream remote branch name.
	UpBranch string

	fileNum int

	// Added new files that are staged, contains copied files
	Added []string
	// Deleted files
	Deleted []string
	// Renamed files, contains RM(rename and modify) files
	Renamed []string
	// Modified files
	Modified []string
	// Unstacked new created files.
	Unstacked []string
	// Unmerged files, they have a merge conflict
	Unmerged []string
}

// NewStatusInfo from string.
func NewStatusInfo(str string) *StatusInfo {
	si := &StatusInfo{}
	return si.FromString(str)
}

// FromString parse and load info
func (si *StatusInfo) FromString(str string) *StatusInfo {
	return si.FromLines(strings.Split(str, "\n"))
}

// FromLines parse and load info
func (si *StatusInfo) FromLines(lines []string) *StatusInfo {
	for _, line := range lines {
		line = strings.Trim(line, " \t")
		if len(line) == 0 {
			continue
		}

		// files
		mark, value := strutil.MustCut(line, " ")
		value = strings.TrimLeft(value, " \t")

		if mark == "##" {
			si.parseBranch(value)
		} else {
			si.addFile(mark, value)
		}
	}
	return si
}

// parse branch line. eg: "main...origin/main [ahead 1]", "No commits yet on main"
func (si *StatusInfo) parseBranch(value string) {
	value = strings.TrimPrefix(value, "No commits yet on ")

	// not match on detached HEAD: "HEAD (no branch)"
	ss := statusRegex.FindStringSubmatch(value)
	if len(ss) > 1 {
		si.Branch, si.UpRemote, si.UpBranch = ss[1], ss[2], ss[3]
	}
}

// add file by the status mark XY. X is the status in the index, Y in the work tree.
// If X is a space, the mark is only Y here.
func (si *StatusInfo) addFile(mark, file string) {
	if len(mark) == 0 || len(mark) > 2 {
		return
	}

	switch mark {
	case "??":
		si.Unstacked = append(si.Unstacked, file)
	case "DD", "AU", "UD", "UA", "DU", "AA", "UU":
		si.Unmerged = append(si.Unmerged, file)
	default:
		switch mark[0] {
		case 'A', 'C':
			si.Added = append(si.Added, file)
		case 'D':
			si.Deleted = append(si.Deleted, file)
		case 'R':
			si.Renamed = append(si.Renamed, file)
		case 'M', 'T': // T: type changed. eg: file to symlink
			si.Modified = append(si.Modified, file)
		default:
			return
		}
	}
	si.fileNum++
}

// FileNum in git status
func (si *StatusInfo) FileNum() int {
	return si.fileNum
}

// IsCleaned status in workspace
func (si *StatusInfo) IsCleaned() bool {
	return si.fileNum == 0
}
