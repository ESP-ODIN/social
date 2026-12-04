package model

import "errors"

var ErrPostNotFound = errors.New("post not found")

var ErrProfileNotFound = errors.New("profile not found")

var ErrUsernameTaken = errors.New("username already taken")

var ErrUserNotFound = errors.New("user not found")
