//go:build !windows && !darwin

package main

import "errors"

func sendClick(_ string) error {
	return errors.New("click simulation not implemented on this OS")
}