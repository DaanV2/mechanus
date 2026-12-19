package dungeondraft

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// PackageFile is the name of the package holding Dungeondraft's assets.
const PackageFile = "Dungeondraft.pck"

// ErrNoInstallation is returned when the package of Dungeondraft can't be found.
var ErrNoInstallation = errors.New("dungeondraft installation not found")

// FindArchive finds the package with Dungeondraft's assets. dir is the installation folder, or the package itself;
// empty looks in the usual places of the operating system. It returns every path it looked at when it finds none.
func FindArchive(dir string) (string, error) {
	candidates := installCandidates(dir)
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, nil
		}
	}

	return "", fmt.Errorf("%w, looked for: %v", ErrNoInstallation, candidates)
}

func installCandidates(dir string) []string {
	if dir != "" {
		return []string{
			dir,
			filepath.Join(dir, PackageFile),
			filepath.Join(dir, "Contents", "Resources", PackageFile),
			filepath.Join(dir, "Dungeondraft.app", "Contents", "Resources", PackageFile),
		}
	}

	var folders []string
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
			if base := os.Getenv(env); base != "" {
				folders = append(folders,
					filepath.Join(base, "Dungeondraft"),
					filepath.Join(base, "Steam", "steamapps", "common", "Dungeondraft"))
			}
		}
	case "darwin":
		folders = append(folders, "/Applications/Dungeondraft.app/Contents/Resources")
		if home != "" {
			folders = append(folders, filepath.Join(home, "Library", "Application Support", "Steam", "steamapps", "common", "Dungeondraft"))
		}
	default:
		folders = append(folders, "/opt/Dungeondraft")
		if home != "" {
			folders = append(folders,
				filepath.Join(home, "Dungeondraft"),
				filepath.Join(home, ".steam", "steam", "steamapps", "common", "Dungeondraft"),
				filepath.Join(home, ".local", "share", "Steam", "steamapps", "common", "Dungeondraft"))
		}
	}

	result := make([]string, 0, len(folders))
	for _, f := range folders {
		result = append(result, filepath.Join(f, PackageFile))
	}

	return result
}
