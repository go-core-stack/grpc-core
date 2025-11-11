package genmcp

import (
	"errors"
	"go/format"
	"path"

	"google.golang.org/grpc/grpclog"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/go-core-stack/grpc-core/internal/descriptor"
	gen "github.com/go-core-stack/grpc-core/internal/generator"
)

var errNoTargetService = errors.New("no target service defined in the file")

type generator struct {
	reg                *descriptor.Registry
	useRequestContext  bool
	registerFuncSuffix string
	allowPatchFeature  bool
	standalone         bool
	skipPackageName    bool
}

// New returns a generator implementation that produces MCP helper files.
func New(reg *descriptor.Registry, useRequestContext bool, registerFuncSuffix string,
	allowPatchFeature, standalone bool, skipPackageName bool) gen.Generator {
	return &generator{
		reg:                reg,
		useRequestContext:  useRequestContext,
		registerFuncSuffix: registerFuncSuffix,
		allowPatchFeature:  allowPatchFeature,
		standalone:         standalone,
		skipPackageName:    skipPackageName,
	}
}

type packageInfo struct {
	Dir   string
	GoPkg descriptor.GoPackage
}

func (g *generator) Generate(targets []*descriptor.File) ([]*descriptor.ResponseFile, error) {
	var files []*descriptor.ResponseFile
	pkgMap := map[string]*packageInfo{}

	for _, file := range targets {
		if grpclog.V(1) {
			grpclog.Infof("Processing %s", file.GetName())
		}

		code, hasContent, err := g.generateFile(file)
		if err == errNoTargetService {
			if grpclog.V(1) {
				grpclog.Infof("%s: %v", file.GetName(), err)
			}
			continue
		}
		if err != nil {
			return nil, err
		}

		formatted, err := format.Source([]byte(code))
		if err != nil {
			grpclog.Errorf("%v: %s", err, code)
			return nil, err
		}

		files = append(files, &descriptor.ResponseFile{
			GoPkg: file.GoPkg,
			CodeGeneratorResponse_File: &pluginpb.CodeGeneratorResponse_File{
				Name:    proto.String(file.GeneratedFilenamePrefix + ".mcp.go"),
				Content: proto.String(string(formatted)),
			},
		})

		if hasContent {
			key := file.GoPkg.Path
			if _, ok := pkgMap[key]; !ok {
				pkgMap[key] = &packageInfo{
					Dir:   path.Dir(file.GeneratedFilenamePrefix),
					GoPkg: file.GoPkg,
				}
			}
		}
	}

	for _, pkg := range pkgMap {
		code, err := g.generateInitFile(pkg)
		if err != nil {
			return nil, err
		}
		formatted, err := format.Source([]byte(code))
		if err != nil {
			return nil, err
		}

		files = append(files, &descriptor.ResponseFile{
			GoPkg: pkg.GoPkg,
			CodeGeneratorResponse_File: &pluginpb.CodeGeneratorResponse_File{
				Name:    proto.String(initFilename(pkg.Dir)),
				Content: proto.String(string(formatted)),
			},
		})
	}

	return files, nil
}

func initFilename(dir string) string {
	if dir == "." || dir == "" {
		return "init-mcp.go"
	}
	return path.Join(dir, "init-mcp.go")
}
