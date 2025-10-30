package file

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/osfs"
	"github.com/go-git/go-billy/v5/util"
)

// FileView processes files from a filesystem
type FileView struct {
	fsys billy.Filesystem
}

// NewFileViewWithFsys creates a new FileView with dependency injection
func NewFileView(dirpath string) *FileView {
	return newFileViewWithFsys(osfs.New(dirpath))
}

// newFileViewWithFsys creates a new FileView with dependency injection
func newFileViewWithFsys(fsys billy.Filesystem) *FileView {
	return &FileView{
		fsys: fsys,
	}
}

// IsFileReadable returns true,nil if the file is a regular and readable
// otherwise false, err
func (fv *FileView) IsFileReadable(filepath string) (bool, error) {
	info, err := fv.fsys.Stat(filepath)
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("not a regular file")
	}
	file, err := fv.fsys.Open(filepath)
	if err != nil {
		return false, err
	}
	file.Close()
	return true, nil
}

func (fv *FileView) IsFileExists(filepath string) bool {
	info, err := fv.fsys.Stat(filepath)
	if info != nil {
		return false
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	return true
}

// RemoveIfExists removes files if they exist.
// error is returned if the file can not be removed.
// Attempting to remove a directory is an error.
func (fv *FileView) RemoveIfExists(paths ...string) error {
	// todo: verify every element, then remove if all pass
	for _, p := range paths {
		info, err := fv.fsys.Stat(p)
		if err != nil &&
			errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode().IsDir() {
			return fmt.Errorf("deleting directories is not supported: %s", p)
		}
		if err := fv.fsys.Remove(p); err != nil {
			return err
		}
	}
	return nil
}

func (fv *FileView) ReadFile(filepath string) (string, error) {
	buffer, err := util.ReadFile(fv.fsys, filepath)
	if err != nil {
		return "", err
	}
	return string(buffer), nil
}

// CountLines counts total lines in all .txt files
func (fv *FileView) CountLines() (int, error) {
	totalLines := 0

	err := util.Walk(fv.fsys, ".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() || filepath.Ext(path) != ".txt" {
			return nil
		}

		content, err := util.ReadFile(fv.fsys, path)
		if err != nil {
			return fmt.Errorf("reading file %s: %w", path, err)
		}

		lines := strings.Split(string(content), "\n")
		totalLines += len(lines)

		return nil
	})

	return totalLines, err
}

// ListFiles returns all file paths in the filesystem
func (fv *FileView) ListFiles() ([]string, error) {
	var files []string
	err := util.Walk(fv.fsys, ".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

func (fv *FileView) MakeAllFiles(files map[string]string) error {
	if err := fv.MakeAllDirs(files); err != nil {
		return err
	}
	const publicRwFileMode = 0644
	for filepath, txt := range files {
		if err := util.WriteFile(fv.fsys, filepath, []byte(txt), publicRwFileMode); err != nil {
			return err
		}
	}
	return nil
}

// MakeAllDirs makes the directories in the map keys.
// Directories are made only once. If a directory exists already its skipped.
func (fv *FileView) MakeAllDirs(files map[string]string) error {
	const publicDirMode = 0755
	dirs := dirsSet(files)
	for dir := range dirs {
		if fv.IsFileExists(dir) {
			continue
		}
		if err := fv.fsys.MkdirAll(dir, publicDirMode); err != nil {
			return err
		}
	}
	return nil
}

func dirsSet(files map[string]string) map[string]struct{} {
	set := make(map[string]struct{})
	for filepath := range files {
		dir := path.Dir(filepath)
		if 0 < len(dir) {
			set[dir] = struct{}{}
		}
	}
	return set
}
