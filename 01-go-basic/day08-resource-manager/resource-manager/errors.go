package main

import "errors"

var (
	ErrResourceNotFound = errors.New(
		"resource not found",
	)
	ErrResourceAlreadyExists = errors.New(
		"resource already exists",
	)
	ErrInvalidResource = errors.New(
		"invalid resource",
	)
	ErrInvalidName = errors.New(
		"invalid resource name",
	)
	ErrUnsupportedOperation = errors.New(
		"unsupported operation",
	)
)
