package main

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/google/uuid"
	"impractical.co/clif"
)

func main() {
	var version string
	buildInfo, ok := debug.ReadBuildInfo()
	if ok {
		version = buildInfo.Main.Version
	}
	app := clif.Application{
		Name:                "mkuuid",
		Version:             version,
		Description:         "A UUID generator.",
		DetailedDescription: "mkuuid generates version 7 UUIDs that are sortable but random. It is based on https://github.com/google/uuid.",
		Flags: []clif.FlagDef{
			{
				Name:        "--help",
				Aliases:     []string{"-h"},
				Description: "Display this help output.",
				OnlyToggle:  true,
				IsToggle:    true,
			},
			{
				Name:        "--version",
				Aliases:     []string{"-V"},
				Description: "Display the version of mkuuid installed and exit.",
				OnlyToggle:  true,
				IsToggle:    true,
			},
		},
		Handler: uuidGeneratorBuilder{},
		GlobalMiddleware: []clif.Middleware{
			clif.HelpMiddleware{
				Flags: []string{"help"},
			},
			clif.VersionMiddleware{
				Flags: []string{"version"},
			},
		},
	}
	os.Exit(app.Run(context.Background()))
}

type uuidGeneratorBuilder struct{}

func (uuidGeneratorBuilder) Build(_ context.Context, flags clif.FlagSet, args []string, resp *clif.Response) clif.Handler {
	return uuidGenerator{}
}

type uuidGenerator struct{}

func (uuidGenerator) Handle(ctx context.Context, resp *clif.Response) {
	res, err := uuid.NewV7()
	if err != nil {
		fmt.Fprintln(resp.Error, err.Error())
		resp.Code = 1
		return
	}
	fmt.Fprintln(resp.Output, res.String())
}
