package model

import "errors"

var ErrCommentNotFound = errors.New("comment not found")
var ErrCommentForbidden = errors.New("only the author can update this comment")
