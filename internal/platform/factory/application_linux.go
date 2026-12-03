package factory

import (
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/linux"
)

func NewApplicationInspector() platform.ApplicationInspector { return linux.NewApplicationInspector() }
