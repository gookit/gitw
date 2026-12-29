package gitw_test

import (
	"strings"
	"testing"

	"github.com/gookit/gitw"
	"github.com/gookit/gitw/brinfo"
	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/x/assert"
)

func TestNewRemoteInfo(t *testing.T) {
	URL := "https://github.com/gookit/gitw"

	rt, err := gitw.NewRemoteInfo("origin", URL, gitw.RemoteTypePush)
	assert.NoErr(t, err)
	assert.True(t, rt.Valid())
	assert.False(t, rt.Invalid())
	assert.Eq(t, "origin", rt.Name)
	assert.Eq(t, gitw.RemoteTypePush, rt.Type)
	assert.Eq(t, "github.com", rt.Host)
	assert.Eq(t, "gookit/gitw", rt.RepoPath())
	assert.Eq(t, gitw.SchemeHTTPS, rt.Scheme)
	assert.Eq(t, gitw.ProtoHTTP, rt.Proto)
	assert.Eq(t, rt.URL, rt.RawURLOfHTTP())

	URL = "git@github.com:gookit/gitw.git"
	rt, err = gitw.NewRemoteInfo("origin", URL, gitw.RemoteTypePush)
	assert.NoErr(t, err)
	assert.Eq(t, "github.com", rt.Host)
	assert.Eq(t, "gookit/gitw", rt.Path())
	assert.Eq(t, gitw.SchemeGIT, rt.Scheme)
	assert.Eq(t, gitw.ProtoSSH, rt.Proto)
	assert.Eq(t, "https://github.com/gookit/gitw", rt.RawURLOfHTTP())
}

func TestNewRemoteInfo_httpPort(t *testing.T) {
	for _, tt := range []struct {
		host, literal string
	}{
		{"git.example.com", "git.example.com"},
		{"2001:db8::1", "[2001:db8::1]"},
	} {
		t.Run(tt.host, func(t *testing.T) {
			addr := tt.literal + ":8443"
			raw := "https://" + addr + "/org/project.git"
			rt, err := gitw.NewRemoteInfo("origin", raw, gitw.RemoteTypeFetch)
			if !assert.NoErr(t, err) {
				return
			}
			assert.Eq(t, tt.host, rt.Host)
			assert.Eq(t, 8443, rt.Port)
			assert.Eq(t, addr, rt.HostWithPort())
			assert.Eq(t, "https://"+addr, rt.HTTPHost())
			assert.Eq(t, "http://"+addr, rt.HTTPHost(true))
			assert.Eq(t, "https://"+addr+"/org/project", rt.URLOfHTTPS())
			assert.Eq(t, "http://"+addr+"/org/project", rt.URLOfHTTP())
			assert.Eq(t, raw, rt.RawURLOfHTTP())
			assert.Eq(t, "git@"+tt.literal+":org/project.git", rt.GitURL())
		})
	}
}

func TestNewRemoteInfo_httpMultiGroupPath(t *testing.T) {
	for _, raw := range []string{
		"http://git.example.com/group/sub/project",
		"https://git.example.com/group/sub/project.git",
	} {
		rt, err := gitw.NewRemoteInfo("origin", raw, gitw.RemoteTypePush)
		if !assert.NoErr(t, err) {
			continue
		}
		assert.Eq(t, "group/sub", rt.Group)
		assert.Eq(t, "project", rt.Repo)
		assert.Eq(t, "group/sub/project", rt.RepoPath())
		assert.Eq(t, "git@git.example.com:group/sub/project.git", rt.GitURL())
	}
}

func TestNewRemoteInfo_sshAndGit(t *testing.T) {
	URL := "ssh://git@github.com:gookit/gitw.git"
	rt, err := gitw.NewRemoteInfo("origin", URL, gitw.RemoteTypePush)
	assert.NoErr(t, err)
	assert.Eq(t, "github.com", rt.Host)
	assert.Eq(t, "gookit/gitw", rt.Path())
	assert.Eq(t, gitw.SchemeGIT, rt.Scheme)
	assert.Eq(t, gitw.ProtoSSH, rt.Proto)
	assert.Eq(t, "https://github.com/gookit/gitw", rt.RawURLOfHTTP())
}

func TestNewRemoteInfo_sshURLPath(t *testing.T) {
	URL := "ssh://git@github.com/gookit/gitw.git"
	rt, err := gitw.NewRemoteInfo("origin", URL, gitw.RemoteTypePush)
	if !assert.NoErr(t, err) {
		return
	}
	assert.Eq(t, "github.com", rt.Host)
	assert.Eq(t, "gookit/gitw", rt.Path())
	assert.Eq(t, gitw.SchemeGIT, rt.Scheme)
	assert.Eq(t, gitw.ProtoSSH, rt.Proto)
	assert.Eq(t, "https://github.com/gookit/gitw", rt.RawURLOfHTTP())
}

func TestNewRemoteInfo_sshMultiGroupPath(t *testing.T) {
	URL := "git@gitlab.example.com:group/sub/repo.git"
	rt, err := gitw.NewRemoteInfo("origin", URL, gitw.RemoteTypePush)
	if !assert.NoErr(t, err) {
		return
	}
	assert.Eq(t, "gitlab.example.com", rt.Host)
	assert.Eq(t, "group/sub/repo", rt.Path())
	assert.Eq(t, "group/sub", rt.Group)
	assert.Eq(t, "repo", rt.Repo)
	assert.Eq(t, gitw.SchemeGIT, rt.Scheme)
	assert.Eq(t, gitw.ProtoSSH, rt.Proto)
	assert.Eq(t, "https://gitlab.example.com/group/sub/repo", rt.RawURLOfHTTP())
}

func TestNewRemoteInfo_sshAndGit_port(t *testing.T) {
	URL := "ssh://git@github.com:3455/gookit/gitw.git"
	// URL := "git@github.com:3455/gookit/gitw.git"
	// info, err := url.Parse(URL)
	// dump.P(info)

	rt, err := gitw.NewRemoteInfo("origin", URL, gitw.RemoteTypePush)
	dump.P(rt)
	assert.NoErr(t, err)
	assert.Eq(t, "github.com", rt.Host)
	assert.Eq(t, "github.com:3455", rt.HostWithPort())
	assert.Eq(t, "gookit/gitw", rt.Path())
	assert.Eq(t, gitw.SchemeGIT, rt.Scheme)
	assert.Eq(t, gitw.ProtoSSH, rt.Proto)
	assert.Eq(t, "https://github.com/gookit/gitw", rt.RawURLOfHTTP())
}

func TestParseBranchLine_simple(t *testing.T) {
	_, err := gitw.ParseBranchLine("* ", false)
	assert.Err(t, err)

	_, err = gitw.ParseBranchLine("* (HEAD)", false)
	assert.Err(t, err)

	info, err := gitw.ParseBranchLine("* fea/new_br001", false)
	assert.NoErr(t, err)

	assert.True(t, info.Current)
	assert.True(t, info.IsValid())
	assert.False(t, info.IsRemoted())
	assert.Eq(t, "", info.Remote)
	assert.Eq(t, "fea/new_br001", info.Name)
	assert.Eq(t, "fea/new_br001", info.Short)

	info, err = gitw.ParseBranchLine("  remotes/source/my_new_br ", false)
	assert.NoErr(t, err)

	assert.False(t, info.Current)
	assert.True(t, info.IsValid())
	assert.True(t, info.IsRemoted())
	assert.Eq(t, "source", info.Remote)
	assert.Eq(t, "remotes/source/my_new_br", info.Name)
	assert.Eq(t, "my_new_br", info.Short)
}

func TestParseBranchLine_verbose(t *testing.T) {
	info, err := gitw.ParseBranchLine("* fea/new_br001              73j824d the message 001", true)
	assert.NoErr(t, err)

	assert.True(t, info.Current)
	assert.True(t, info.IsValid())
	assert.False(t, info.IsRemoted())
	assert.Eq(t, "", info.Remote)
	assert.Eq(t, "fea/new_br001", info.Name)
	assert.Eq(t, "fea/new_br001", info.Short)
	assert.Eq(t, "73j824d", info.Hash)
	assert.Eq(t, "the message 001", info.HashMsg)

	info, err = gitw.ParseBranchLine("  remotes/source/my_new_br   6fb8dcd the message 003 ", true)
	assert.NoErr(t, err)
	dump.P(info)

	assert.False(t, info.Current)
	assert.True(t, info.IsValid())
	assert.True(t, info.IsRemoted())
	assert.Eq(t, "source", info.Remote)
	assert.Eq(t, "remotes/source/my_new_br", info.Name)
	assert.Eq(t, "my_new_br", info.Short)
	assert.Eq(t, "6fb8dcd", info.Hash)
	assert.Eq(t, "the message 003", info.HashMsg)

	_, err = gitw.ParseBranchLine("* （头指针在 v0.2.3 分离） 3c08adf chore: update readme add branch info docs", true)
	assert.Err(t, err)
	_, err = gitw.ParseBranchLine("* (HEAD detached at pull/29/merge)                                    62f3455 Merge cfc79b748e176c1c9e266c8bc413c87fe974acef into c9503c2aef993a2cf582d90c137deda53c9bca68", true)
	assert.Err(t, err)
}

func TestBranchInfo_parse_simple(t *testing.T) {
	gitOut := `
  fea/new_br001
* master
  my_new_br 
  remotes/origin/my_new_br 
  remotes/source/my_new_br 
`
	bis := gitw.NewBranchInfos(gitOut)
	bis.Parse()
	// dump.P(bis)

	assert.NoErr(t, bis.LastErr())
	assert.NotEmpty(t, bis.Current())
	assert.NotEmpty(t, bis.Locales())
	assert.NotEmpty(t, bis.Remotes(""))
	assert.Eq(t, "master", bis.Current().Name)
}

func TestBranchInfo_parse_invalid(t *testing.T) {
	gitOut := `
  fea/new_br001
* (HEAD)
  my_new_br 
  remotes/origin/my_new_br 
`
	bis := gitw.NewBranchInfos(gitOut)
	bis.Parse()
	// dump.P(bis)

	assert.Err(t, bis.LastErr())
	assert.Nil(t, bis.Current())
	assert.NotEmpty(t, bis.Locales())
	assert.NotEmpty(t, bis.Remotes("origin"))
}

func TestBranchInfos_SetBrLinesAfterParse(t *testing.T) {
	bis := gitw.NewBranchInfos("* old\n  remotes/origin/old\n* (HEAD)").Parse()
	assert.Err(t, bis.LastErr())

	bis.SetBrLines([]string{"* main", "  remotes/upstream/main"})
	bis.Parse()
	assert.NoErr(t, bis.LastErr())
	assert.Eq(t, "main", bis.Current().Name)
	assert.False(t, bis.HasLocal("old"))
	assert.False(t, bis.HasRemote("old", "origin"))
	assert.True(t, bis.HasRemote("main", "upstream"))

	bis.SetBrLines(nil)
	bis.Parse()
	assert.Nil(t, bis.Current())
	assert.Empty(t, bis.All())
}

func TestBranchInfo_parse_verbose(t *testing.T) {
	gitOut := `
  fea/new_br001              73j824d the message 001
* master                     7r60d4f the message 002
  my_new_br                  6fb8dcd the message 003
  remotes/origin/my_new_br   6fb8dcd the message 003
  remotes/source/my_new_br   6fb8dcd the message 003
`

	bis := gitw.EmptyBranchInfos()
	bis.SetBrLines(strings.Split(strings.TrimSpace(gitOut), "\n"))
	bis.Parse()
	// dump.P(bis)

	assert.NoErr(t, bis.LastErr())
	assert.NotEmpty(t, bis.Current())
	assert.NotEmpty(t, bis.Locales())
	assert.NotEmpty(t, bis.Remotes(""))
	assert.Eq(t, "master", bis.Current().Name)
	assert.True(t, bis.HasLocal("fea/new_br001"))

	t.Run("BranchInfos search", func(t *testing.T) {
		testBranchInfosSearch(bis, t)
	})

	t.Run("BranchInfos searchV2", func(t *testing.T) {
		testBranchInfosSearchV2(bis, t)
	})
}

func testBranchInfosSearch(bis *gitw.BranchInfos, t *testing.T) {
	// search
	rets := bis.Search("new", gitw.BrSearchLocal)
	assert.NotEmpty(t, rets)
	assert.Len(t, rets, 2)

	// search
	rets = bis.Search("new", gitw.BrSearchRemote)
	assert.NotEmpty(t, rets)
	assert.Len(t, rets, 2)

	// search
	rets = bis.Search("origin:new", gitw.BrSearchRemote)
	assert.NotEmpty(t, rets)
	assert.Len(t, rets, 1)
	assert.True(t, rets[0].IsRemoted())
	assert.Eq(t, "origin", rets[0].Remote)
}

func testBranchInfosSearchV2(bis *gitw.BranchInfos, t *testing.T) {
	// search v2 use glob
	mch := brinfo.NewGlobMatch("*new*")
	opt := &gitw.SearchOpt{Limit: 5, Flag: gitw.BrSearchAll}
	rets := bis.SearchV2(mch, opt)
	assert.Len(t, rets, 4)

	// search v2 use glob on local
	opt.Flag = gitw.BrSearchLocal
	mch = brinfo.NewGlobMatch("*new*")
	rets = bis.SearchV2(mch, opt)
	assert.Len(t, rets, 2)

	// search v2 use contains
	mch = brinfo.NewContainsMatch("new")
	rets = bis.SearchV2(mch, opt)
	assert.Len(t, rets, 2)

	// search v2 use prefix
	mch = brinfo.NewPrefixMatch("my")
	rets = bis.SearchV2(mch, opt)
	assert.Len(t, rets, 1)

	// search v2 use suffix
	opt.Flag = gitw.BrSearchLocal
	mch = brinfo.NewSuffixMatch("new_br")
	rets = bis.SearchV2(mch, opt)
	assert.Len(t, rets, 1)

}

func TestStatusInfo_FromLines(t *testing.T) {
	text := `
## master...origin/fea/master
 RM app/Common/GitLocal/GitFlow.php -> app/Common/GitLocal/GitFactory.php
  M app/Common/GitLocal/GitHub.php
 ?? app/Common/GitLocal/GitConst.php
  D tmp/delete-some.file
`
	si := gitw.NewStatusInfo(text)

	dump.P(si)
	assert.Eq(t, "master", si.Branch)
	assert.Eq(t, "origin", si.UpRemote)
	assert.Eq(t, "fea/master", si.UpBranch)
	assert.False(t, si.IsCleaned())
	assert.Gt(t, si.FileNum(), 2)
}

func TestStatusInfo_branchLine(t *testing.T) {
	tests := []struct {
		line, branch, remote, upBranch string
	}{
		{"## main...origin/main", "main", "origin", "main"},
		{"## main...origin/main [ahead 1, behind 2]", "main", "origin", "main"},
		{"## main...origin/main [gone]", "main", "origin", "main"},
		{"## feature/v1.2...origin/feature/v1.2", "feature/v1.2", "origin", "feature/v1.2"},
		{"## dev...main", "dev", "", "main"}, // upstream is a local branch
		{"## main", "main", "", ""},
		{"## No commits yet on main", "main", "", ""},
		{"## HEAD (no branch)", "", "", ""},
	}

	for _, tt := range tests {
		si := gitw.NewStatusInfo(tt.line)
		assert.Eq(t, tt.branch, si.Branch, tt.line)
		assert.Eq(t, tt.remote, si.UpRemote, tt.line)
		assert.Eq(t, tt.upBranch, si.UpBranch, tt.line)
		assert.True(t, si.IsCleaned(), tt.line)
	}
}

func TestStatusInfo_fileMarks(t *testing.T) {
	si := gitw.NewStatusInfo(`## main
A  new.go
AM new2.go
M  staged.go
 M changed.go
MM both.go
D  removed.go
R  old.go -> moved.go
RD old2.go -> moved2.go
UU conflict.go
?? untracked.go
!! ignored.go
`)

	assert.Eq(t, []string{"new.go", "new2.go"}, si.Added)
	assert.Eq(t, []string{"staged.go", "changed.go", "both.go"}, si.Modified)
	assert.Eq(t, []string{"removed.go"}, si.Deleted)
	assert.Eq(t, []string{"old.go -> moved.go", "old2.go -> moved2.go"}, si.Renamed)
	assert.Eq(t, []string{"conflict.go"}, si.Unmerged)
	assert.Eq(t, []string{"untracked.go"}, si.Unstacked)
	assert.Eq(t, 10, si.FileNum())

	// only a new staged file
	assert.False(t, gitw.NewStatusInfo("A  new.go").IsCleaned())
}
