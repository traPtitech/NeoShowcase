package fakes

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
)

var _ domain.GitService = (*Git)(nil)

// Remote is what is served at a repository URL.
type Remote struct {
	// Refs is branch name -> commit hash.
	Refs   map[string]string `json:"refs"`
	Access RemoteAccess      `json:"access"`
}

// RemoteAccess is who can read a remote: everyone, unless either a user or deploy keys are set.
type RemoteAccess struct {
	Username string `json:"username"`
	Password string `json:"password"`
	// DeployKeys are public keys in the form shown on the dashboard.
	DeployKeys []string `json:"deployKeys"`
}

// Commit is a commit that can be fetched from any remote.
type Commit struct {
	Hash    string    `json:"hash"`
	Message string    `json:"message"`
	Author  string    `json:"author"`
	Date    time.Time `json:"date"`
}

// Git plays the git hosts.
type Git struct {
	systemKey *ssh.PublicKeys

	lock    sync.RWMutex
	remotes map[string]Remote
	commits map[string]Commit
}

func NewGit(systemKey *ssh.PublicKeys) *Git {
	return &Git{
		systemKey: systemKey,
		remotes:   make(map[string]Remote),
		commits:   make(map[string]Commit),
	}
}

// SetRemote serves remote at url. URLs that nothing is served at cannot be fetched.
func (g *Git) SetRemote(url string, remote Remote) {
	g.lock.Lock()
	defer g.lock.Unlock()
	g.remotes[url] = remote
}

func (g *Git) AddCommit(commit Commit) {
	g.lock.Lock()
	defer g.lock.Unlock()
	g.commits[commit.Hash] = commit
}

func (g *Git) allows(access RemoteAccess, repo *domain.Repository) (bool, error) {
	switch {
	case access.Username != "":
		auth := repo.Auth.V
		return auth.Method == domain.RepositoryAuthMethodBasic &&
			auth.Username == access.Username && auth.Password == access.Password, nil
	case len(access.DeployKeys) > 0:
		if repo.Auth.V.Method != domain.RepositoryAuthMethodSSH {
			return false, nil
		}
		key := g.systemKey
		if pem := repo.Auth.V.SSHKey; pem != "" {
			var err error
			key, err = domain.IntoPublicKey(domain.PrivateKey(pem))
			if err != nil {
				return false, err
			}
		}
		publicKey := domain.Base64EncodedPublicKey(key.Signer.PublicKey())
		for _, deployKey := range access.DeployKeys {
			// a comment may follow
			if deployKey == publicKey || strings.HasPrefix(deployKey, publicKey+" ") {
				return true, nil
			}
		}
		return false, nil
	default:
		return true, nil
	}
}

func (g *Git) remote(repo *domain.Repository) (Remote, error) {
	g.lock.RLock()
	defer g.lock.RUnlock()
	remote, ok := g.remotes[repo.URL]
	if !ok {
		return Remote{}, oops.Errorf("repository not found: %s", repo.URL)
	}
	allowed, err := g.allows(remote.Access, repo)
	if err != nil {
		return Remote{}, err
	}
	if !allowed {
		return Remote{}, oops.Errorf("authentication required: %s", repo.URL)
	}
	return remote, nil
}

func (g *Git) ResolveRefs(_ context.Context, repo *domain.Repository) (map[string]string, error) {
	remote, err := g.remote(repo)
	if err != nil {
		return nil, err
	}
	refs := make(map[string]string, 2*len(remote.Refs)+1)
	for branch, hash := range remote.Refs {
		refs[branch] = hash
		refs["refs/heads/"+branch] = hash
	}
	if hash, ok := remote.Refs["main"]; ok {
		refs["HEAD"] = hash
	}
	return refs, nil
}

func (g *Git) CloneRepository(context.Context, string, *domain.Repository, string) error {
	// only the actual builder does this
	return oops.New("not supported by the fake")
}

func (g *Git) CreateBareRepository(_ string, repo *domain.Repository) (domain.GitRepository, error) {
	return &gitRepository{git: g, repo: repo}, nil
}

type gitRepository struct {
	git  *Git
	repo *domain.Repository
}

func (r *gitRepository) Fetch(context.Context, []string) error {
	_, err := r.git.remote(r.repo)
	return err
}

func (r *gitRepository) GetCommit(hash string) (*domain.RepositoryCommit, error) {
	r.git.lock.RLock()
	defer r.git.lock.RUnlock()
	commit, ok := r.git.commits[hash]
	if !ok {
		return nil, oops.Errorf("commit not found: %s", hash)
	}
	signature := domain.CommitAuthorSignature{Name: commit.Author, Email: commit.Author + "@example.com", Date: commit.Date}
	return &domain.RepositoryCommit{
		Hash:      commit.Hash,
		Author:    signature,
		Committer: signature,
		Message:   commit.Message,
	}, nil
}
