package file 

import (
	"os"
	"path"
	"testing"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/util"
	"github.com/stretchr/testify/require"
)

func TestFileView_IsFileReadable(t *testing.T) {
	type args struct {
		fsys     billy.Filesystem
		filepath string
	}
	tests := []struct {
		name    string
		setup   func(t *testing.T) args
		want    bool
		wantErr bool
	}{
		{
			name: "file_exists_and_is_readable",
			setup: func(t *testing.T) args {
				return args{
					fsys:     setupReadableFile(),
					filepath: "test.txt",
				}
			},
			want:    true,
			wantErr: false,
		},
		{
			name: "file_does_not_exist",
			setup: func(t *testing.T) args {
				return args{
					fsys:     setupEmptyFS(),
					filepath: "nonexistent.txt",
				}
			},
			want:    false,
			wantErr: true,
		},
		{
			name: "path_is_directory",
			setup: func(t *testing.T) args {
				return args{
					fsys:     setupWithDirectory(),
					filepath: "subdir",
				}
			},
			want:    false,
			wantErr: true,
		},
		{
			name: "empty_filepath",
			setup: func(t *testing.T) args {
				return args{
					fsys:     setupEmptyFS(),
					filepath: "",
				}
			},
			want:    false,
			wantErr: true,
		},
		{
			name: "file_in_subdirectory",
			setup: func(t *testing.T) args {
				return args{
					fsys:     setupFileInSubdir(),
					filepath: "subdir/file.txt",
				}
			},
			want:    true,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			args := tt.setup(t)
			fv := newFileViewWithFsys(args.fsys)
			have, err := fv.IsFileReadable(args.filepath)
			require.Equal(t, tt.wantErr, err != nil)
			if tt.wantErr {
				return
			}
			require.Equal(t, tt.want, have)
		})
	}
}

func TestFileView_RemoveIfs(t *testing.T) {
	tests := []struct {
		name    string
		fsys    billy.Filesystem
		paths   []string
		wantErr bool
	}{
		{
			name:    "empty_case",
			fsys:    nil,
			paths:   []string{},
			wantErr: false,
		},
		{
			name:    "single_file_exists",
			fsys:    setupReadableFile(),
			paths:   []string{"test.txt"},
			wantErr: false,
		},
		{
			name:    "single_file_not_exists",
			fsys:    setupEmptyFS(),
			paths:   []string{"nonexistent.txt"},
			wantErr: false,
		},
		{
			name:    "try_remove_directory",
			fsys:    setupWithDirectory(),
			paths:   []string{"subdir"},
			wantErr: true,
		},
		{
			name:    "multiple_files_all_exist",
			fsys:    setupThreeFiles(),
			paths:   []string{"file1.txt", "file3.json"},
			wantErr: false,
		},
		{
			name:    "multiple_files_mixed_existence",
			fsys:    setupThreeFiles(),
			paths:   []string{"file1.txt", "nonexistent.txt", "file3.json"},
			wantErr: false,
		},
		{
			name:    "file_in_subdirectory",
			fsys:    setupFileInSubdir(),
			paths:   []string{"subdir/file.txt"},
			wantErr: false,
		},
		{
			name:    "all_files_do_not_exist",
			fsys:    setupEmptyFS(),
			paths:   []string{"file1.txt", "file2.txt", "file3.txt"},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fv := FileView{
				fsys: tt.fsys,
			}
			err := fv.RemoveIfExists(tt.paths...)
			require.Equal(t, tt.wantErr, err != nil)

			// Verify files were actually removed (if no error expected)
			if !tt.wantErr && tt.fsys != nil {
				for _, p := range tt.paths {
					_, err := tt.fsys.Stat(p)
					// File should not exist after removal
					require.True(t, os.IsNotExist(err), "file %s should not exist after removal", p)
				}
			}
		})
	}
}

func TestFileView_CountLines(t *testing.T) {
	t.Parallel()
	fv := newFileViewWithFsys(setupThreeFiles())
	have, err := fv.CountLines()
	require.NoError(t, err)
	// file1.txt has 3 lines, file2.txt has 2 lines, file4.txt has 1 line
	// Total: 6 lines (file3.json is not counted as it's not .txt)
	require.Equal(t, have, 6)
}

func TestFileView_ListFiles(t *testing.T) {
	t.Parallel()
	fv := newFileViewWithFsys(setupConfigData())

	files, err := fv.ListFiles()
	require.NoError(t, err)
	require.Equal(t, len(files), 3)

	// Check that specific files exist
	expectedFiles := map[string]bool{
		"readme.txt":           false,
		"config/settings.json": false,
		"data/output.csv":      false,
	}

	for _, file := range files {
		if _, exists := expectedFiles[file]; exists {
			expectedFiles[file] = true
		}
	}

	for file, found := range expectedFiles {
		if !found {
			t.Errorf("Expected file %s not found in results", file)
		}
	}
}

func TestFileView_EmptyFilesystem(t *testing.T) {
	t.Parallel()
	fv := newFileViewWithFsys(setupEmptyFS())
	have, err := fv.CountLines()
	require.NoError(t, err)
	require.Equal(t, have, 0)

	files, err := fv.ListFiles()
	require.NoError(t, err)
	require.Equal(t, len(files), 0)
}

func TestFileView_FileWithNoNewlines(t *testing.T) {
	t.Parallel()

	fv := newFileViewWithFsys(setupOneFile())
	have, err := fv.CountLines()
	require.NoError(t, err)
	require.Equal(t, have, 1, "A file with no newlines still counts as 1 line")
}

func TestFileView_MakeAllDirs(t *testing.T) {
	tests := []struct {
		name    string
		fsys    billy.Filesystem
		files   map[string]string
		wantErr bool
	}{
		{
			name:    "three_files_one_subdir",
			fsys:    memfs.New(),
			files:   setupThreeFileMap(),
			wantErr: false,
		},
		{
			name:    "files_in_root_only",
			fsys:    memfs.New(),
			files:   setupRootOnlyMap(),
			wantErr: false,
		},
		{
			name:    "empty_file_map",
			fsys:    memfs.New(),
			files:   setupEmptyMap(),
			wantErr: false,
		},
		{
			name:    "deeply_nested_directories",
			fsys:    memfs.New(),
			files:   setupDeeplyNestedMap(),
			wantErr: false,
		},
		{
			name:    "multiple_different_subdirs",
			fsys:    memfs.New(),
			files:   setupMultipleSubdirsMap(),
			wantErr: false,
		},
		{
			name:    "mixed_root_and_subdirs",
			fsys:    memfs.New(),
			files:   setupMixedRootAndSubdirsMap(),
			wantErr: false,
		},
		{
			name:    "directories_already_exist",
			fsys:    setupFSWithExistingDirs(),
			files:   setupThreeFileMap(),
			wantErr: false,
		},
		{
			name:    "single_file_in_deep_subdir",
			fsys:    memfs.New(),
			files:   setupSingleDeepFileMap(),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fv := &FileView{
				fsys: tt.fsys,
			}
			err := fv.MakeAllDirs(tt.files)
			require.Equal(t, tt.wantErr, err != nil)

			// Verify directories were actually created by trying to write a test file
			if !tt.wantErr {
				for filepath := range tt.files {
					dir := getDirFromPath(filepath)
					if dir != "" && dir != "." {
						// Try to create a test file in the directory to verify it exists
						testFile := path.Join(dir, ".test")
						f, err := tt.fsys.Create(testFile)
						require.NoError(t, err, "should be able to create file in directory %s", dir)
						f.Close()
						tt.fsys.Remove(testFile)
					}
				}
			}
		})
	}
}

func setupThreeFileMap() map[string]string {
	return map[string]string{
		"file1.txt":        "line 1\nline 2\nline 3",
		"subdir/file2.txt": "line 1\nline 2",
		"file3.json":       "not counted",
		"subdir/file4.txt": "single line",
	}
}

func setupRootOnlyMap() map[string]string {
	return map[string]string{
		"file1.txt": "content1",
		"file2.txt": "content2",
		"file3.txt": "content3",
	}
}

func setupEmptyMap() map[string]string {
	return map[string]string{}
}

func setupDeeplyNestedMap() map[string]string {
	return map[string]string{
		"a/b/c/d/e/file.txt": "deeply nested",
		"x/y/z/file.txt":     "another nested",
	}
}

func setupMultipleSubdirsMap() map[string]string {
	return map[string]string{
		"dir1/file1.txt": "content1",
		"dir2/file2.txt": "content2",
		"dir3/file3.txt": "content3",
		"dir1/file4.txt": "content4",
		"dir2/file5.txt": "content5",
	}
}

func setupMixedRootAndSubdirsMap() map[string]string {
	return map[string]string{
		"root1.txt":        "root file 1",
		"root2.txt":        "root file 2",
		"subdir/file1.txt": "subdir file",
		"other/file2.txt":  "other subdir file",
	}
}

func setupSingleDeepFileMap() map[string]string {
	return map[string]string{
		"very/deep/nested/path/file.txt": "single deep file",
	}
}

func setupFSWithExistingDirs() billy.Filesystem {
	fs := memfs.New()
	// Pre-create the directories that will be needed
	fs.MkdirAll("subdir", 0755)
	return fs
}

func getDirFromPath(filepath string) string {
	dir := path.Dir(filepath)
	if dir == "." {
		return ""
	}
	return dir
}

// CLAUDE this is the EXAMPLE setup
func setupThreeFiles() billy.Filesystem {
	return mustMakeFiles(map[string]string{
		"file1.txt":        "line 1\nline 2\nline 3",
		"subdir/file2.txt": "line 1\nline 2",
		"file3.json":       "not counted",
		"subdir/file4.txt": "single line",
	})
}

func setupEmptyFS() billy.Filesystem {
	return memfs.New()
}

func setupOneFile() billy.Filesystem {
	fs := memfs.New()
	util.WriteFile(fs, "single.txt", []byte("no newline here"), 0644)
	return fs
}

func setupConfigData() billy.Filesystem {
	return mustMakeFiles(map[string]string{
		"readme.txt":           "hello",
		"config/settings.json": "{}",
		"data/output.csv":      "a,b,c",
	})
}

func setupReadableFile() billy.Filesystem {
	return mustMakeFiles(map[string]string{
		"test.txt": "test content",
	})
}

func setupWithDirectory() billy.Filesystem {
	return mustMakeFiles(map[string]string{
		"subdir/dummy.txt": "placeholder",
	})
}

func setupFileInSubdir() billy.Filesystem {
	return mustMakeFiles(map[string]string{
		"subdir/file.txt": "content in subdirectory",
	})
}

func mustMakeFiles(files map[string]string) billy.Filesystem {
	fv := newFileViewWithFsys(memfs.New())
	if err := fv.MakeAllFiles(files); err != nil {
		panic(err)
	}
	return fv.fsys
}
