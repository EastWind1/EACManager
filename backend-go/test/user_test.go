package test

import (
	"backend-go/internal/security"
	"backend-go/internal/user"
	"backend-go/pkg/result"
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/suite"
)

// UserServiceTest 用户服务测试
type UserServiceTest struct {
	BaseSuite
	srv      *user.Service
	testUser *user.DTO
}

func TestUserService(t *testing.T) {
	suite.Run(t, new(UserServiceTest))
}

func (s *UserServiceTest) SetupSuite() {
	s.BaseSuite.SetupSuite()
	s.srv = s.App.User
}

func (s *UserServiceTest) SetupTest() {
	s.BaseSuite.SetupTest()
	s.Ctx = s.adminContext(s.Ctx)
	s.testUser = &user.DTO{
		AuthorityUser: security.AuthorityUser{Username: "testUser", Password: "password123", Roles: []security.RoleDTO{{Code: "ADMIN"}}},
		Name:          "测试用户",
	}
}

// adminContext 准备一个管理员调用者：空库通过初始化接口创建首个管理员，
// 已有数据的库复用现成管理员
// 写入都在测试事务内，用例结束随事务回滚。
func (s *UserServiceTest) adminContext(ctx context.Context) context.Context {
	required, err := s.srv.IsInitializationRequired(ctx)
	s.NoError(err)
	if required {
		admin, err := s.srv.Initialize(ctx, &user.DTO{
			AuthorityUser: security.AuthorityUser{Username: "testAdmin", Password: "Password123"},
			Name:          "测试管理员",
		})
		s.NoError(err)
		full, err := s.App.Security.Authenticate.LoadUserById(ctx, admin.ID)
		s.NoError(err)
		s.NotNil(full)
		return security.SetUserToCtx(ctx, full)
	}

	admin, err := s.srv.FindEnabledUsersByRole(ctx, security.AdminRoleCode)
	s.NoError(err)
	s.NotEmpty(admin)
	full, err := s.App.Security.Authenticate.LoadUserById(ctx, admin[0].ID)
	s.NoError(err)
	s.NotNil(full)
	return security.SetUserToCtx(ctx, full)
}

func (s *UserServiceTest) create() *user.DTO {
	created, err := s.srv.Create(s.Ctx, s.testUser)
	s.Require().NoError(err)
	return created
}

func (s *UserServiceTest) TestCreate() {
	created := s.create()

	s.NotZero(created.ID)
	s.Equal("testUser", created.Username)
	s.Equal("测试用户", created.Name)
}

// TestCreateDuplicateUsername 用户名唯一性由数据库约束兜底。
func (s *UserServiceTest) TestCreateDuplicateUsername() {
	s.create()

	duplicate := &user.DTO{
		AuthorityUser: security.AuthorityUser{Username: "testUser", Password: "password123", Roles: []security.RoleDTO{{Code: "USER"}}},
		Name:          "重复用户",
	}
	_, err := s.srv.Create(s.Ctx, duplicate)
	s.Error(err)
	s.Contains(err.Error(), "用户名已存在")
}

func (s *UserServiceTest) TestLogin() {
	s.create()

	res, err := s.srv.Login(s.Ctx, "testUser", "password123")
	s.NoError(err)
	s.NotNil(res)
	s.NotEmpty(res.Token)
	s.NotNil(res.User)
	s.Equal("testUser", res.User.Username)
}

func (s *UserServiceTest) TestLoginWithWrongPassword() {
	s.create()

	_, err := s.srv.Login(s.Ctx, "testUser", "wrong-password")
	s.Error(err)
	s.Contains(err.Error(), "用户名或密码错误")
}

func (s *UserServiceTest) TestLoginDisabledUser() {
	created := s.create()
	err := s.App.Security.Authenticate.Disable(s.Ctx, created.ID)
	s.NoError(err)

	_, err = s.srv.Login(s.Ctx, "testUser", "password123")
	s.Error(err)
	s.Contains(err.Error(), "用户已禁用")
}

// TestUpdateCannotChangeUsername 用户名是账户定位标识，只能改资料字段。
func (s *UserServiceTest) TestUpdateCannotChangeUsername() {
	created := s.create()
	created.Username = "changedName"

	_, err := s.srv.Update(s.Ctx, created)
	s.Error(err)
	s.Contains(err.Error(), "用户名不能修改")
}

func (s *UserServiceTest) TestUpdate() {
	created := s.create()

	created.Name = "更新后的名称"
	created.Phone = "13900139000"
	updated, err := s.srv.Update(s.Ctx, created)
	s.NoError(err)
	s.Equal("更新后的名称", updated.Name)
	s.Equal("13900139000", updated.Phone)
}

// TestCannotDisableSelf 当前账户不能禁用自己，否则会立刻失去登录能力。
func (s *UserServiceTest) TestCannotDisableSelf() {
	err := s.App.Security.Authenticate.Disable(s.Ctx, s.UserID)
	s.Error(err)
	s.Contains(err.Error(), "不能禁用自己")
}

// TestGetAllLimitedToSelf 非管理员用户列表只返回自己，避免按接口枚举账户。
func (s *UserServiceTest) TestGetAllLimitedToSelf() {
	other := &user.DTO{
		AuthorityUser: security.AuthorityUser{Username: "scopeUser", Password: "password123", Roles: []security.RoleDTO{{Code: "USER"}}},
		Name:          "普通用户",
	}
	created, err := s.srv.Create(s.Ctx, other)
	s.Require().NoError(err)

	full, err := s.App.Security.Authenticate.LoadUserById(s.Ctx, created.ID)
	s.Require().NoError(err)
	userCtx := security.SetUserToCtx(s.Ctx, full)

	page, err := s.srv.GetAll(userCtx, &result.QueryParam{
		PageIndex: new(0),
		PageSize:  new(10),
	})
	s.NoError(err)
	s.Equal(1, page.TotalCount)
	s.Len(page.Items, 1)
	s.Equal("scopeUser", page.Items[0].Username)
}

// TestGetAllForAdmin 管理员能分页看到多个账户。
func (s *UserServiceTest) TestGetAllForAdmin() {
	for i := range 3 {
		newUser := &user.DTO{
			AuthorityUser: security.AuthorityUser{Username: "user" + strconv.Itoa(i), Password: "password123", Roles: []security.RoleDTO{{Code: "ADMIN"}}},
			Name:          "用户" + strconv.Itoa(i),
		}
		_, err := s.srv.Create(s.Ctx, newUser)
		s.NoError(err)
	}

	res, err := s.srv.GetAll(s.Ctx, &result.QueryParam{
		PageIndex: new(0),
		PageSize:  new(10),
	})
	s.NoError(err)
	s.GreaterOrEqual(res.TotalCount, 3)
}
