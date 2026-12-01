package factory

import (
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/linux"
)

func NewCapture() platform.Capture { return linux.NewCapture() }
