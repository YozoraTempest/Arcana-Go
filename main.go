package main

import (
	_ "Arcana-Go/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"Arcana-Go/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
