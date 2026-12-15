package taskrunner

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// RunHooks manages repository hooks or runs one of their handlers.
func RunHooks(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: go run ./cmd/hooks install|uninstall")
	}
	root, err := repositoryRoot(stderr)
	if err != nil {
		return err
	}
	switch args[0] {
	case "install", "uninstall":
		if len(args) != 1 {
			return fmt.Errorf("%s accepts no arguments", args[0])
		}
		return configureHooks(root, args[0] == "install", stdout, stderr)
	case "pre-commit", "post-commit", "post-checkout":
		if os.Getenv("GOPHINQ_HOOK_ACTIVE") != "" {
			return errors.New("recursive hook execution is not allowed")
		}
	default:
		return fmt.Errorf("unknown hook command %q", args[0])
	}
	switch args[0] {
	case "pre-commit":
		if len(args) != 1 {
			return errors.New("pre-commit accepts no arguments")
		}
		return preCommit(root, stdout, stderr)
	case "post-commit":
		if len(args) != 1 {
			return errors.New("post-commit accepts no arguments")
		}
		return postCommit(root, stdout, stderr)
	default:
		if len(args) != 4 || (args[3] != "0" && args[3] != "1") {
			return errors.New("post-checkout requires old revision, new revision, and checkout type")
		}
		if args[3] == "0" {
			return nil
		}
		return postCheckout(root, stdout, stderr)
	}
}

func hookCommand(dir string, stdout, stderr io.Writer, name string, args ...string) error {
	cmd := exec.Command(name, args...) // #nosec G204 -- Commands and arguments are constructed internally.
	cmd.Dir = dir
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Env = append(os.Environ(), "GOPHINQ_HOOK_ACTIVE=1")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run %s: %w", name, err)
	}
	return nil
}

func gitOutput(root string, stderr io.Writer, args ...string) (string, error) {
	var out bytes.Buffer
	if err := hookCommand(root, &out, stderr, "git", args...); err != nil {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(out.String(), "\n"), "\r"), nil
}

func hookConfig(root string, stderr io.Writer, args ...string) ([]string, error) {
	cmd := exec.Command("git", args...) // #nosec G204 -- Git config arguments are constructed internally.
	cmd.Dir = root
	cmd.Stderr = stderr
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return nil, nil
		}
		return nil, fmt.Errorf("read Git hook configuration: %w", err)
	}
	return strings.Split(strings.TrimSuffix(string(out), "\n"), "\n"), nil
}

func configureHooks(root string, install bool, stdout, stderr io.Writer) error {
	worktreeConfig, err := hookConfig(root, stderr, "config", "--bool", "--get", "extensions.worktreeConfig")
	if err != nil {
		return err
	}
	if len(worktreeConfig) > 0 && worktreeConfig[len(worktreeConfig)-1] == "true" {
		worktreeHooks, err := hookConfig(root, stderr, "config", "--worktree", "--get-all", "core.hooksPath")
		if err != nil {
			return err
		}
		if len(worktreeHooks) > 0 {
			return errors.New("refusing to change hooks while worktree-specific hook configuration exists")
		}
	}
	local, err := hookConfig(root, stderr, "config", "--local", "--get-all", "core.hooksPath")
	if err != nil {
		return err
	}
	if !install {
		if len(local) == 0 {
			return errors.New("repository-local hooks are not installed")
		}
		if len(local) != 1 || strings.TrimSpace(local[0]) != ".hooks" {
			return errors.New("refusing to remove custom repository-local hook configuration")
		}
		if err := hookCommand(root, stdout, stderr, "git", "config", "--local", "--unset", "core.hooksPath"); err != nil {
			return err
		}
		_, err := fmt.Fprintln(stdout, "Repository-local hooks uninstalled.")
		return err
	}

	effective, err := hookConfig(root, stderr, "config", "--get-all", "core.hooksPath")
	if err != nil {
		return err
	}
	if len(local) == 1 && strings.TrimSpace(local[0]) == ".hooks" &&
		len(effective) > 0 && strings.TrimSpace(effective[len(effective)-1]) == ".hooks" {
		_, err := fmt.Fprintln(stdout, "Repository-local hooks are already installed.")
		return err
	}
	if len(effective) != 0 || len(local) != 0 {
		return errors.New("refusing to overwrite existing core.hooksPath configuration")
	}
	hooksDir, err := gitOutput(root, stderr, "rev-parse", "--git-path", "hooks")
	if err != nil {
		return err
	}
	if !filepath.IsAbs(hooksDir) {
		hooksDir = filepath.Join(root, hooksDir)
	}
	existing, err := os.ReadDir(hooksDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect existing hooks: %w", err)
	}
	for _, entry := range existing {
		if !strings.HasSuffix(entry.Name(), ".sample") {
			return fmt.Errorf("refusing to override existing hook %s", filepath.Join(hooksDir, entry.Name()))
		}
	}
	for _, name := range []string{"pre-commit", "post-commit", "post-checkout"} {
		info, err := os.Stat(filepath.Join(root, ".hooks", name))
		if err != nil {
			return fmt.Errorf("inspect managed hook %s: %w", name, err)
		}
		if !info.Mode().IsRegular() || (runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0) {
			return fmt.Errorf("managed hook %s is not an executable file", name)
		}
	}
	if err := hookCommand(root, stdout, stderr, "git", "config", "--local", "core.hooksPath", ".hooks"); err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, "Repository-local hooks installed.")
	return err
}

func preCommit(root string, stdout, stderr io.Writer) (err error) {
	if err := hookCommand(root, stdout, stderr, "git", "diff", "--cached", "--check"); err != nil {
		return fmt.Errorf("staged diff check: %w", err)
	}
	snapshot, err := os.MkdirTemp("", "gophinq-index-")
	if err != nil {
		return fmt.Errorf("create index snapshot: %w", err)
	}
	defer func() {
		if cleanupErr := os.RemoveAll(snapshot); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("remove index snapshot: %w", cleanupErr))
		}
	}()
	if err := snapshotIndex(root, snapshot, stderr); err != nil {
		return fmt.Errorf("materialize staged files: %w", err)
	}
	var unformatted bytes.Buffer
	if err := hookCommand(snapshot, &unformatted, stderr, "gofmt", "-l", "."); err != nil {
		return fmt.Errorf("check staged formatting: %w", err)
	}
	if unformatted.Len() != 0 {
		if _, err := io.Copy(stdout, &unformatted); err != nil {
			return err
		}
		return errors.New("staged Go files need formatting")
	}
	for _, args := range [][]string{
		{"test", "./..."},
		{"vet", "./..."},
		{"tool", "github.com/securego/gosec/v2/cmd/gosec", "./..."},
	} {
		cmd := exec.Command("go", args...) // #nosec G204 -- The Go commands and tool are fixed above.
		cmd.Dir = snapshot
		cmd.Stdout = stdout
		cmd.Stderr = stderr
		cmd.Env = append(securityEnvironment(os.Environ(), true), "GOWORK=off", "GOPHINQ_HOOK_ACTIVE=1")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("validate staged files with go %s: %w", args[0], err)
		}
	}
	return nil
}

type indexEntry struct {
	mode   string
	object string
	path   string
}

func snapshotIndex(root, snapshot string, stderr io.Writer) error {
	var listing bytes.Buffer
	if err := hookCommand(root, &listing, stderr, "git", "ls-files", "--stage", "-z"); err != nil {
		return err
	}
	var entries []indexEntry
	var input strings.Builder
	for _, line := range bytes.Split(listing.Bytes(), []byte{0}) {
		if len(line) == 0 {
			continue
		}
		metadata, path, ok := strings.Cut(string(line), "\t")
		fields := strings.Fields(metadata)
		if !ok || len(fields) != 3 || fields[2] != "0" {
			return fmt.Errorf("unmerged or invalid index entry %q", line)
		}
		if fields[0] == "160000" {
			return errors.New("staged submodules cannot be validated in the index snapshot")
		}
		if fields[0] != "100644" && fields[0] != "100755" && fields[0] != "120000" {
			return fmt.Errorf("unsupported index mode %s for %q", fields[0], path)
		}
		localPath := filepath.FromSlash(path)
		if !filepath.IsLocal(localPath) {
			return fmt.Errorf("invalid staged path %q", path)
		}
		entries = append(entries, indexEntry{mode: fields[0], object: fields[1], path: localPath})
		input.WriteString(fields[1] + "\n")
	}
	cmd := exec.Command("git", "--no-replace-objects", "cat-file", "--batch")
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(input.String())
	cmd.Stderr = stderr
	cmd.Env = append(os.Environ(), "GOPHINQ_HOOK_ACTIVE=1")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start git cat-file: %w", err)
	}
	readErr := readIndexObjects(bufio.NewReader(pipe), snapshot, entries)
	if readErr != nil {
		if killErr := cmd.Process.Kill(); killErr != nil && !errors.Is(killErr, os.ErrProcessDone) {
			readErr = errors.Join(readErr, killErr)
		}
	}
	waitErr := cmd.Wait()
	if readErr != nil {
		return readErr
	}
	if waitErr != nil {
		return fmt.Errorf("run git cat-file: %w", waitErr)
	}
	return nil
}

func readIndexObjects(reader *bufio.Reader, snapshot string, entries []indexEntry) (err error) {
	root, err := os.OpenRoot(snapshot)
	if err != nil {
		return fmt.Errorf("open index snapshot: %w", err)
	}
	defer func() {
		err = errors.Join(err, root.Close())
	}()
	for _, entry := range entries {
		header, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read object header for %q: %w", entry.path, err)
		}
		fields := strings.Fields(header)
		if len(fields) != 3 || fields[0] != entry.object || fields[1] != "blob" {
			return fmt.Errorf("invalid object header for %q: %q", entry.path, header)
		}
		size, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil || size < 0 {
			return fmt.Errorf("invalid object size for %q: %q", entry.path, fields[2])
		}
		if err := root.MkdirAll(filepath.Dir(entry.path), 0o700); err != nil {
			return fmt.Errorf("create directory for %q: %w", entry.path, err)
		}
		if entry.mode == "120000" {
			if size > 32768 {
				return fmt.Errorf("symlink target for %q is too long", entry.path)
			}
			target := make([]byte, int(size))
			if _, err := io.ReadFull(reader, target); err != nil {
				return fmt.Errorf("read symlink %q: %w", entry.path, err)
			}
			link := string(target)
			if filepath.IsAbs(link) || !filepath.IsLocal(filepath.Join(filepath.Dir(entry.path), link)) {
				return fmt.Errorf("staged symlink %q points outside the index snapshot", entry.path)
			}
			if err := root.Symlink(link, entry.path); err != nil {
				return fmt.Errorf("create staged symlink %q: %w", entry.path, err)
			}
		} else {
			mode := os.FileMode(0o644)
			if entry.mode == "100755" {
				mode = 0o755
			}
			file, err := root.OpenFile(entry.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
			if err != nil {
				return fmt.Errorf("create staged file %q: %w", entry.path, err)
			}
			_, copyErr := io.CopyN(file, reader, size)
			closeErr := file.Close()
			if err := errors.Join(copyErr, closeErr); err != nil {
				return fmt.Errorf("write staged file %q: %w", entry.path, err)
			}
		}
		newline, err := reader.ReadByte()
		if err != nil || newline != '\n' {
			return fmt.Errorf("invalid object boundary for %q", entry.path)
		}
	}
	return nil
}

func postCommit(root string, stdout, stderr io.Writer) error {
	if err := hookCommand(root, stdout, stderr, "git", "log", "-1", "--format=Commit: %h %s"); err != nil {
		return err
	}
	if err := showBranch(root, stdout, stderr); err != nil {
		return err
	}
	return hookCommand(root, stdout, stderr, "git", "status", "--short")
}

func showBranch(root string, stdout, stderr io.Writer) error {
	branch, err := gitOutput(root, stderr, "branch", "--show-current")
	if err != nil {
		return err
	}
	if branch == "" {
		branch = "(detached HEAD)"
	}
	_, err = fmt.Fprintf(stdout, "Branch: %s\n", branch)
	return err
}

func postCheckout(root string, stdout, stderr io.Writer) error {
	if err := showBranch(root, stdout, stderr); err != nil {
		return err
	}
	if err := hookCommand(root, stdout, stderr, "go", "version"); err != nil {
		return err
	}
	return hookCommand(root, stdout, stderr, "go", "env", "-json", "GOMOD", "GOTOOLCHAIN")
}
