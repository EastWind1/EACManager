package test

import (
	"backend-go/internal/company"
	"backend-go/pkg/result"
	"testing"

	"github.com/stretchr/testify/suite"
)

// CompanyServiceTest CompanyService集成测试
type CompanyServiceTest struct {
	BaseSuite
	srv     *company.Service
	testCom *company.DTO
}

func TestCompanyService(t *testing.T) {
	suite.Run(t, new(CompanyServiceTest))
}

func (s *CompanyServiceTest) SetupSuite() {
	s.BaseSuite.SetupSuite()
	s.srv = s.App.Company
}

func (s *CompanyServiceTest) SetupTest() {
	s.BaseSuite.SetupTest()
	s.testCom = &company.DTO{
		Name:         "测试公司",
		ContactName:  "联系人",
		ContactPhone: "13800138000",
	}
}

func (s *CompanyServiceTest) TestCreate() {
	created, err := s.srv.Create(s.Ctx, s.testCom)
	s.NoError(err)

	s.NotZero(created.ID)
	s.Equal(s.testCom.Name, created.Name)
	s.Equal(s.testCom.ContactName, created.ContactName)
}
func (s *CompanyServiceTest) TestFindEnabledExcludesDisabled() {
	enabled := &company.DTO{Name: "启用公司", ContactName: "联系人"}
	disabled := &company.DTO{Name: "停用公司", ContactName: "联系人"}
	createdEnabled, err := s.srv.Create(s.Ctx, enabled)
	s.NoError(err)
	createdDisabled, err := s.srv.Create(s.Ctx, disabled)
	s.NoError(err)
	s.NoError(s.srv.Disable(s.Ctx, createdDisabled.ID))

	res, err := s.srv.FindEnabled(s.Ctx, new(result.QueryParam{}))
	s.NoError(err)
	names := make([]string, 0, len(res.Items))
	for _, item := range res.Items {
		names = append(names, item.Name)
	}
	s.Contains(names, createdEnabled.Name)
	s.NotContains(names, createdDisabled.Name)
}

// TestCreateBlankName 公司名称是必填项。
func (s *CompanyServiceTest) TestCreateBlankName() {
	_, err := s.srv.Create(s.Ctx, &company.DTO{Name: "   "})
	s.Error(err)
}

// TestUpdateDoesNotReenable 启用状态只由 Disable 维护，普通编辑不能顺手恢复。
func (s *CompanyServiceTest) TestUpdateDoesNotReenable() {
	created, err := s.srv.Create(s.Ctx, s.testCom)
	s.NoError(err)
	s.NoError(s.srv.Disable(s.Ctx, created.ID))

	created.Disabled = false
	created.ContactName = "更新后的联系人"
	_, err = s.srv.Update(s.Ctx, created)
	s.NoError(err)

	found, err := s.srv.FindByName(s.Ctx, created.Name)
	s.NoError(err)
	s.Empty(found)
}

func (s *CompanyServiceTest) TestFindByName() {
	_, err := s.srv.Create(s.Ctx, s.testCom)
	s.NoError(err)

	found, err := s.srv.FindByName(s.Ctx, s.testCom.Name)
	s.NoError(err)

	s.NotEmpty(found)
	s.Equal(s.testCom.Name, found[0].Name)
}

func (s *CompanyServiceTest) TestUpdate() {
	created, err := s.srv.Create(s.Ctx, s.testCom)
	s.NoError(err)

	created.ContactName = "更新后的联系人"
	created.ContactPhone = "13900139000"
	created.Address = "更新后的地址"
	updated, err := s.srv.Update(s.Ctx, created)
	s.NoError(err)

	s.Equal("更新后的联系人", updated.ContactName)
	s.Equal("13900139000", updated.ContactPhone)
	s.Equal("更新后的地址", updated.Address)
}
