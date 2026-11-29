//go:build !linux

package main

import "errors"

func openStudyFiles(string) (studyFileReader, string, error) {
	return nil, "", errors.New("wallet study: local file access is unsupported on this platform")
}
