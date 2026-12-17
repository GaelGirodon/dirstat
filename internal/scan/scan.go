package scan

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/gaelgirodon/dirstat/internal/log"
)

// Scan lists all files and directories in the given directory and collect statistics.
func Scan(dir string) (files []*FileStat, err error) {
	// Current directory hierarchy (indexes in the files array)
	// [child-dir-index, sub-child-dir-index, ... , current-dir-index]
	var stack []int
	dirPath, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("invalid root directory: %v", dir)
	}
	log.Printf("Scanning %s\n", dir)
	err = filepath.WalkDir(dirPath, func(path string, entry fs.DirEntry, err error) error {
		// Skip unreadable file or directory
		if err != nil {
			log.Printf("Skipping %q due to error: %v\n", path, err)
			return nil
		}
		// Get the relative path to the current file from the root directory
		relPath, err := filepath.Rel(dirPath, path)
		if err != nil {
			log.Printf("Skipping %q (unable to get the relative path)\n", path)
			return nil
		}
		nextFileIndex := len(files)
		// Update the stack, "close" exited directories statistics,
		// up to the nearest common parent directory (= still "opened")
		for len(stack) > 1 && !strings.HasPrefix(relPath, files[stack[len(stack)-1]].Path+string(os.PathSeparator)) {
			// Navigate to the parent directory and combine stats
			dirIndex := stack[len(stack)-1]
			files[dirIndex].Recursive.Children.End = nextFileIndex
			stack = stack[:len(stack)-1]
			files[stack[len(stack)-1]].combineStat(*(files[dirIndex]), dirIndex)
		}
		// Get directory/file statistics
		if entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				log.Printf("Skipping %q (unable to get directory info)\n", path)
				return filepath.SkipDir
			}
			stat := NewDirectoryStat(relPath, info)
			stat.Recursive.Children.Start = nextFileIndex /* this dir future index */ + 1
			files = append(files, stat)          // Append the directory to the files list
			stack = append(stack, nextFileIndex) // Navigate down to the child directory
		} else if entry.Type().IsRegular() {
			info, err := entry.Info()
			if err != nil {
				log.Printf("Skipping %q (unable to get regular file info)\n", path)
				return nil
			}
			stat := NewFileStat(relPath, info)
			files = append(files, stat)                                  // Append the file to the files list
			files[stack[len(stack)-1]].combineStat(*stat, nextFileIndex) // Update current directory statistics
		} else {
			log.Printf("Skipping %q (not a directory nor a regular file)\n", path)
			return nil
		}
		log.Printf("%d files scanned\r", len(files))
		return nil
	})
	if err != nil {
		log.Printf("error scanning the path %q: %v\n", dir, err)
		return
	}
	// Navigate back up to the root directory and combine stats
	for len(stack) > 1 {
		dirIndex := stack[len(stack)-1]
		files[dirIndex].Recursive.Children.End = len(files)
		stack = stack[:len(stack)-1]
		files[stack[len(stack)-1]].combineStat(*(files[dirIndex]), dirIndex)
	}
	// Close root directory info and make its path absolute
	files[0].Recursive.Children.End = len(files)
	files[0].Path = dirPath
	log.Printf("%d files scanned\n", len(files))
	return
}
