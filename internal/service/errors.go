package service

import "errors"

var ErrUserNotFound = errors.New("user not found")
var ErrUnauthorized = errors.New("unauthorized")
var ErrInsufficientBalance = errors.New("insufficient balance")
