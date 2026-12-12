package builder

import (
	"context"
	"io"

	buildkit "github.com/moby/buildkit/client"
	"github.com/moby/buildkit/client/llb"
	"github.com/samber/oops"
	"github.com/tonistiigi/fsutil"
)

func (s *ServiceImpl) buildStaticExtract(
	ctx context.Context,
	st *state,
	ch chan *buildkit.SolveStatus,
) error {
	ls := llb.Image(s.tmpDestImage(st.app, st.build))
	// ビルドで生成された静的ファイルのみを含むScratchイメージを構成
	def, err := llb.
		Scratch().
		File(llb.Copy(ls, st.staticDest, "/", &llb.CopyInfo{
			CopyDirContentsOnly: true,
			CreateDestPath:      true,
			AllowWildcard:       true,
		})).
		Marshal(ctx)
	if err != nil {
		return oops.Wrapf(err, "marshaling llb")
	}
	mount, err := fsutil.NewFS(st.repositoryTempDir)
	if err != nil {
		return oops.Wrapf(err, "creating mount")
	}
	_, err = s.buildkit.Solve(ctx, def, buildkit.SolveOpt{
		Exports: []buildkit.ExportEntry{{
			Type:   buildkit.ExporterTar,
			Output: func(_ map[string]string) (io.WriteCloser, error) { return st.artifactTempFile, nil },
		}},
		LocalMounts: map[string]fsutil.FS{
			"local-src": mount,
		},
		Session: s.authSessions(st.app.ID, st.Logger()),
	}, ch)
	return err
}

func (s *ServiceImpl) buildStaticCleanup(
	ctx context.Context,
	st *state,
) error {
	return s.regclient.DeleteImage(ctx, s.imageConfig.TmpImageName(st.app.ID), s.imageTag(st.build))
}
