package factory

import (
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/linux"
)

func NewMedia(root string) platform.Media { return linux.NewMedia(root) }
