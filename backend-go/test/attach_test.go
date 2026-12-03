package test

import (
	"backend-go/internal/attach"
	"backend-go/internal/security"
	"backend-go/internal/user"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

const testNamespace = "TEST_ATTACH"

// ServiceTest 附件服务测试
type ServiceTest struct {
	BaseSuite
	srv *attach.Service
}

func TestService(t *testing.T) {
	suite.Run(t, new(ServiceTest))
}

func (s *ServiceTest) SetupSuite() {
	s.BaseSuite.SetupSuite()
	s.srv = s.App.Attach.Service
}

func (s *ServiceTest) upload(name string) attach.DTO {
	headers, err := s.UploadFileHeaders(name, "attach content")
	s.NoError(err)
	attaches, err := s.srv.Upload(s.Ctx, testNamespace, headers)
	s.NoError(err)
	s.Len(attaches, 1)
	return attaches[0]
}

func (s *ServiceTest) TestValidName() {
	// 路径分隔符与 .. 会逃出附件目录，必须拒绝；单独的点号是合法文件名
	for _, name := range []string{"a.pdf", "合同 1.xlsx", "...", "a..b", "."} {
		s.NoError(attach.ValidName(name))
	}
	for _, name := range []string{"a/b", `a\b`, ".."} {
		s.Error(attach.ValidName(name))
	}
}

// TestUploadRejectsInvalidNamespace 命名空间直接参与存储路径，不能包含分隔符。
func (s *ServiceTest) TestUploadRejectsInvalidNamespace() {
	headers, err := s.UploadFileHeaders("附件.txt", "attach content")
	s.NoError(err)

	_, err = s.srv.Upload(s.Ctx, "BAD/NS", headers)
	s.Error(err)
	s.Contains(err.Error(), "附件命名空间不合法")
}

// TestPersistRejectsUnknownID 批量提交任一 id 不存在时整体失败，不能部分提交。
func (s *ServiceTest) TestPersistRejectsUnknownID() {
	uploaded := s.upload("批量提交附件.txt")

	err := s.srv.Persist(s.Ctx, []uint{uint(uploaded.ID), 999999})
	s.Error(err)
	s.Contains(err.Error(), "附件不存在")

	// 事务内没有发生部分提交，仍可单独提交
	s.NoError(s.srv.Persist(s.Ctx, []uint{uint(uploaded.ID)}))
}

// TestTransientAttachmentOnlyVisibleToUploader 未绑定单据的暂存附件只对上传者可见。
func (s *ServiceTest) TestTransientAttachmentOnlyVisibleToUploader() {
	uploaded := s.upload("私有暂存附件.txt")

	created, err := s.App.User.Create(s.Ctx, &user.DTO{
		AuthorityUser: security.AuthorityUser{
			Username: "attachOtherUser",
			Password: "User123456",
			Roles:    []security.RoleDTO{{Code: "USER"}},
		},
		Name: "其他用户",
	})
	s.Require().NoError(err)
	full, err := s.App.Security.Authenticate.LoadUserById(s.Ctx, created.ID)
	s.Require().NoError(err)
	otherCtx := security.SetUserToCtx(s.Ctx, full)

	_, err = s.srv.GetPath(otherCtx, uploaded.ID)
	s.Error(err)
	s.Contains(err.Error(), "无权访问该附件")

	err = s.srv.Persist(otherCtx, []uint{uint(uploaded.ID)})
	s.Error(err)
	s.Contains(err.Error(), "无权访问该附件")
}

// TestUploadPersistsTransient 上传即落库，key 位于命名空间下，状态为瞬时态
func (s *ServiceTest) TestUploadPersistsTransient() {
	uploaded := s.upload("附件.txt")
	s.Positive(uploaded.ID)

	readable, err := s.srv.GetPath(s.Ctx, uploaded.ID)
	s.NoError(err)
	s.NotNil(readable.Attachment)
}

// TestPersist 只能提交一次
func (s *ServiceTest) TestPersist() {
	uploaded := s.upload("待提交附件.txt")
	ids := []uint{uint(uploaded.ID)}

	s.NoError(s.srv.Persist(s.Ctx, ids))

	readable, err := s.srv.GetPath(s.Ctx, ids[0])
	s.NoError(err)
	s.NotNil(readable.Attachment)

	s.Error(s.srv.Persist(s.Ctx, ids))
}

// TestDelete 删除附件及其物理文件
func (s *ServiceTest) TestDelete() {
	uploaded := s.upload("待删除附件.txt")
	ids := []uint{uploaded.ID}

	readable, err := s.srv.GetPath(s.Ctx, uploaded.ID)
	s.NoError(err)

	s.NoError(s.srv.Delete(s.Ctx, ids))

	_, err = s.srv.GetPath(s.Ctx, ids[0])
	s.Error(err)
	s.False(attach.Exists(readable.Path))
}

// TestCleanTransientFiles 过期游离附件按状态回收
func (s *ServiceTest) TestCleanTransientFiles() {
	uploaded := s.upload("过期游离附件.txt")

	s.NoError(s.Tx.Exec("update attachment set created_date = ? where id = ?", time.Now().Add(-8*24*time.Hour), uploaded.ID).Error)

	s.NoError(s.srv.CleanTransientFiles(s.Ctx))

	_, err := s.srv.GetPath(s.Ctx, uploaded.ID)
	s.Error(err)
}
