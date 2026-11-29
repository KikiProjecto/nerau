package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"syscall"
)

type linuxStudyFiles struct {
	mu    sync.Mutex
	root  *os.File
	total int64
}

func openStudyFiles(manifestPath string) (studyFileReader, string, error) {
	if manifestPath == "" {
		return nil, "", errors.New("wallet study: invalid manifest path")
	}
	abs, err := filepath.Abs(manifestPath)
	if err != nil {
		return nil, "", errors.New("wallet study: invalid manifest path")
	}
	name := filepath.Base(abs)
	if !validStudyBasename(name) {
		return nil, "", errors.New("wallet study: invalid manifest name")
	}
	fd, err := syscall.Open(filepath.Dir(abs), syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, "", errors.New("wallet study: cannot open study directory")
	}
	return &linuxStudyFiles{root: os.NewFile(uintptr(fd), "wallet-study-root")}, name, nil
}

func (r *linuxStudyFiles) Read(name string) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.root == nil {
		return nil, errors.New("wallet study: input reader closed")
	}
	if !validStudyBasename(name) {
		return nil, errors.New("wallet study: invalid input name")
	}
	remaining := int64(studyMaxTotalBytes) - r.total
	if remaining <= 0 {
		return nil, errors.New("wallet study: total input limit exceeded")
	}
	fd, err := syscall.Openat(int(r.root.Fd()), name, syscall.O_RDONLY|syscall.O_CLOEXEC|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, errors.New("wallet study: cannot open input")
	}
	f := os.NewFile(uintptr(fd), "wallet-study-input")
	defer f.Close()
	before, err := f.Stat()
	if err != nil || !before.Mode().IsRegular() {
		return nil, errors.New("wallet study: input must be a regular file")
	}
	if before.Size() < 0 || before.Size() > studyMaxFileBytes || before.Size() > remaining {
		return nil, errors.New("wallet study: input byte limit exceeded")
	}
	pre, ok := before.Sys().(*syscall.Stat_t)
	if !ok {
		return nil, errors.New("wallet study: cannot inspect input")
	}
	data, err := io.ReadAll(io.LimitReader(f, before.Size()))
	r.total += int64(len(data))
	if err != nil {
		return nil, errors.New("wallet study: cannot read input")
	}
	after, err := f.Stat()
	if err != nil || !after.Mode().IsRegular() {
		return nil, errors.New("wallet study: input changed while reading")
	}
	post, ok := after.Sys().(*syscall.Stat_t)
	if !ok || int64(len(data)) != before.Size() || pre.Dev != post.Dev || pre.Ino != post.Ino || pre.Mode != post.Mode || pre.Nlink != post.Nlink || pre.Size != post.Size || pre.Mtim != post.Mtim || pre.Ctim != post.Ctim {
		return nil, errors.New("wallet study: input changed while reading")
	}
	return data, nil
}

func (r *linuxStudyFiles) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.root == nil {
		return nil
	}
	f := r.root
	r.root = nil
	if err := f.Close(); err != nil {
		return errors.New("wallet study: cannot close input reader")
	}
	return nil
}
