package test

import (
	"backend-go/internal/attach"
	"backend-go/internal/bill"
	"backend-go/internal/security"
	"backend-go/internal/user"
	"backend-go/pkg/result"
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// BillServiceTest 服务单动作集成测试
type BillServiceTest struct {
	BaseSuite
	srv      *bill.Service
	testBill *bill.DTO
}

func TestBillService(t *testing.T) {
	suite.Run(t, new(BillServiceTest))
}

func (s *BillServiceTest) SetupSuite() {
	s.BaseSuite.SetupSuite()
	s.srv = s.App.Bill.Service
}

func (s *BillServiceTest) SetupTest() {
	s.BaseSuite.SetupTest()
	s.testBill = &bill.DTO{
		State:          bill.Created,
		ProjectName:    "测试项目",
		ProjectAddress: "测试地址",
		TotalAmount:    2000.00,
		OrderDate:      new(time.Time),
		Details: []bill.DetailDTO{
			{
				Device:    "测试设备",
				UnitPrice: 1000.00,
				Quantity:  2,
				Subtotal:  2000.00,
			},
		},
	}
}

func (s *BillServiceTest) create() *bill.DTO {
	created, err := s.srv.Create(s.Ctx, s.testBill)
	s.Require().NoError(err)
	return created
}

func (s *BillServiceTest) TestCreate() {
	created := s.create()

	s.NotZero(created.ID)
	s.NotEmpty(created.Number)
	s.Equal(bill.Created, created.State)
	s.Len(created.Assignees, 1)
	s.Equal(s.UserID, created.Assignees[0].ID)
}

// TestCreateWithDuplicateNumber 手填单号必须唯一。
func (s *BillServiceTest) TestCreateWithDuplicateNumber() {
	number := "DUP" + strconv.FormatInt(time.Now().UnixNano(), 10)
	s.testBill.Number = number
	s.create()

	_, err := s.srv.Create(s.Ctx, s.testBill)
	s.Error(err)
	s.Contains(err.Error(), "单据编号已存在")
}

// TestCreateWithUnsafeNumber 单号参与导出目录拼接，必须拒绝路径字符。
func (s *BillServiceTest) TestCreateWithUnsafeNumber() {
	for _, number := range []string{"BAD/NUM", `BAD\NUM`, ".."} {
		dto := &bill.DTO{
			State:          bill.Created,
			Number:         number,
			ProjectName:    "非法单号项目",
			ProjectAddress: "测试地址",
			TotalAmount:    100.00,
			OrderDate:      new(time.Time),
			Details: []bill.DetailDTO{{
				Device:    "测试设备",
				UnitPrice: 100.00,
				Quantity:  1,
				Subtotal:  100.00,
			}},
		}
		_, err := s.srv.Create(s.Ctx, dto)
		s.Error(err, "单号 %q 应被拒绝", number)
	}
}

func (s *BillServiceTest) TestFindByParam() {
	for i := range 3 {
		dto := &bill.DTO{
			State:          bill.Created,
			ProjectName:    "测试项目" + strconv.Itoa(i),
			ProjectAddress: "测试地址" + strconv.Itoa(i),
			TotalAmount:    2000.00,
			OrderDate:      new(time.Time),
			Details: []bill.DetailDTO{{
				Device:    "测试设备" + strconv.Itoa(i),
				UnitPrice: 1000.00,
				Quantity:  2,
				Subtotal:  2000.00,
			}},
		}
		_, err := s.srv.Create(s.Ctx, dto)
		s.NoError(err)
	}

	queryParam := &bill.QueryParam{
		ProjectName: "测试项目",
		PageIndex:   new(0),
		PageSize:    new(10),
	}
	bills, err := s.App.Bill.Query.FindByParam(s.Ctx, queryParam)
	s.NoError(err)
	s.GreaterOrEqual(bills.TotalCount, 3)
}

// TestPaginationBounds 分页参数越界必须报错，超过上限则按上限裁剪。
func (s *BillServiceTest) TestPaginationBounds() {
	_, err := s.App.Bill.Query.FindByParam(s.Ctx, &bill.QueryParam{
		PageIndex: new(-1),
		PageSize:  new(10),
	})
	s.Error(err)

	_, err = s.App.Bill.Query.FindByParam(s.Ctx, &bill.QueryParam{
		PageIndex: new(0),
		PageSize:  new(0),
	})
	s.Error(err)

	res, err := s.App.Bill.Query.FindByParam(s.Ctx, &bill.QueryParam{
		PageIndex: new(0),
		PageSize:  new(1000),
	})
	s.NoError(err)
	s.Equal(result.MaxPageSize, res.PageSize)
}

func (s *BillServiceTest) TestUpdate() {
	created := s.create()

	created.ProjectName = "更新后的项目"
	updated, err := s.srv.Update(s.Ctx, created)
	s.NoError(err)
	s.Equal("更新后的项目", updated.ProjectName)
}

func (s *BillServiceTest) TestDelete() {
	created := s.create()

	res, err := s.srv.Delete(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Equal(1, res.SuccessCount)

	_, err = s.App.Bill.Query.FindByID(s.Ctx, created.ID)
	s.Error(err)

	var detailCount int64
	s.NoError(s.Tx.Table("service_bill_detail").Where("service_bill_id = ?", created.ID).Count(&detailCount).Error)
	s.Zero(detailCount)
	var assigneeCount int64
	s.NoError(s.Tx.Table("service_bill_assignee").Where("service_bill_id = ?", created.ID).Count(&assigneeCount).Error)
	s.Zero(assigneeCount)
}

// TestStateMachine 覆盖全部合法流转，以及撤销时日期列必须被清空。
func (s *BillServiceTest) TestStateMachine() {
	created := s.create()
	s.Equal(bill.Created, created.State)
	s.Nil(created.ProcessedDate)
	s.Nil(created.FinishedDate)

	_, err := s.srv.Process(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Equal(bill.Processing, s.load(created.ID).State)

	processedAt := time.Now().Add(-time.Hour).Truncate(time.Second)
	_, err = s.srv.Processed(s.Ctx, []uint{created.ID}, &processedAt)
	s.NoError(err)
	processed := s.load(created.ID)
	s.Equal(bill.Processed, processed.State)
	s.Equal(processedAt, processed.ProcessedDate.Truncate(time.Second))

	finishedAt := time.Now().Truncate(time.Second)
	_, err = s.srv.Finish(s.Ctx, []uint{created.ID}, &finishedAt)
	s.NoError(err)
	finished := s.load(created.ID)
	s.Equal(bill.Finished, finished.State)
	s.Equal(finishedAt, finished.FinishedDate.Truncate(time.Second))

	_, err = s.srv.CancelFinish(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Nil(s.load(created.ID).FinishedDate)
	s.Equal(bill.Processed, s.load(created.ID).State)

	_, err = s.srv.CancelProcessed(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Nil(s.load(created.ID).ProcessedDate)
	s.Equal(bill.Processing, s.load(created.ID).State)

	_, err = s.srv.CancelProcess(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Nil(s.load(created.ID).ProcessedDate)
	s.Equal(bill.Created, s.load(created.ID).State)
}

// TestInvalidStateTransitions 状态机只能按固定顺序前进或回退一格。
func (s *BillServiceTest) TestInvalidStateTransitions() {
	now := time.Now()
	cases := []struct {
		name    string
		prepare func(id uint)
		call    func(id uint) (*result.ActionsResult[uint, any], error)
		message string
	}{
		{
			name:    "重复处理",
			prepare: func(id uint) { _, _ = s.srv.Process(s.Ctx, []uint{id}) },
			call:    func(id uint) (*result.ActionsResult[uint, any], error) { return s.srv.Process(s.Ctx, []uint{id}) },
			message: "非创建状态的单据不能处理",
		},
		{
			name: "新建直接处理完成",
			call: func(id uint) (*result.ActionsResult[uint, any], error) {
				return s.srv.Processed(s.Ctx, []uint{id}, &now)
			},
			message: "非处理中状态的单据不能处理完成",
		},
		{
			name:    "新建直接完成",
			call:    func(id uint) (*result.ActionsResult[uint, any], error) { return s.srv.Finish(s.Ctx, []uint{id}, &now) },
			message: "非处理完成状态的单据不能完成",
		},
		{
			name:    "新建取消处理",
			call:    func(id uint) (*result.ActionsResult[uint, any], error) { return s.srv.CancelProcess(s.Ctx, []uint{id}) },
			message: "非处理中状态的单据不能取消处理",
		},
		{
			name: "新建取消处理完成",
			call: func(id uint) (*result.ActionsResult[uint, any], error) {
				return s.srv.CancelProcessed(s.Ctx, []uint{id})
			},
			message: "非处理完成状态的单据不能取消处理完成",
		},
		{
			name:    "新建取消完成",
			call:    func(id uint) (*result.ActionsResult[uint, any], error) { return s.srv.CancelFinish(s.Ctx, []uint{id}) },
			message: "非完成状态的单据不能取消完成",
		},
	}

	for _, tc := range cases {
		created := s.create()
		if tc.prepare != nil {
			tc.prepare(created.ID)
		}
		res, err := tc.call(created.ID)
		s.NoError(err, tc.name)
		s.Equal(0, res.SuccessCount, tc.name)
		s.Equal(1, res.FailCount, tc.name)
		s.Contains(res.Results[0].Message, tc.message, tc.name)
	}
}

// TestNonExistentBillActions 不存在的单据逐项返回失败，而不是整体报错。
func (s *BillServiceTest) TestNonExistentBillActions() {
	cases := map[string]func() (*result.ActionsResult[uint, any], error){
		"delete":        func() (*result.ActionsResult[uint, any], error) { return s.srv.Delete(s.Ctx, []uint{999999}) },
		"cancelProcess": func() (*result.ActionsResult[uint, any], error) { return s.srv.CancelProcess(s.Ctx, []uint{999999}) },
		"cancelProcessed": func() (*result.ActionsResult[uint, any], error) {
			return s.srv.CancelProcessed(s.Ctx, []uint{999999})
		},
		"cancelFinish": func() (*result.ActionsResult[uint, any], error) { return s.srv.CancelFinish(s.Ctx, []uint{999999}) },
	}
	for name, call := range cases {
		res, err := call()
		s.NoError(err, name)
		s.Equal(0, res.SuccessCount, name)
		s.Equal(1, res.FailCount, name)
		s.Contains(res.Results[0].Message, "单据不存在", name)
	}
}

// TestEmptyIDsRejected 所有批量动作都必须拒绝空 ID 列表。
func (s *BillServiceTest) TestEmptyIDsRejected() {
	cases := map[string]func() (*result.ActionsResult[uint, any], error){
		"delete":        func() (*result.ActionsResult[uint, any], error) { return s.srv.Delete(s.Ctx, []uint{}) },
		"process":       func() (*result.ActionsResult[uint, any], error) { return s.srv.Process(s.Ctx, []uint{}) },
		"processed":     func() (*result.ActionsResult[uint, any], error) { return s.srv.Processed(s.Ctx, []uint{}, nil) },
		"finish":        func() (*result.ActionsResult[uint, any], error) { return s.srv.Finish(s.Ctx, []uint{}, nil) },
		"cancelProcess": func() (*result.ActionsResult[uint, any], error) { return s.srv.CancelProcess(s.Ctx, []uint{}) },
		"cancelProcessed": func() (*result.ActionsResult[uint, any], error) {
			return s.srv.CancelProcessed(s.Ctx, []uint{})
		},
		"cancelFinish": func() (*result.ActionsResult[uint, any], error) { return s.srv.CancelFinish(s.Ctx, []uint{}) },
		"assign":       func() (*result.ActionsResult[uint, any], error) { return s.srv.Assign(s.Ctx, []uint{}, nil) },
	}
	for name, call := range cases {
		res, err := call()
		s.Error(err, name)
		s.Contains(err.Error(), "ID 为空", name)
		s.Nil(res, name)
	}

	_, err := s.srv.Export(s.Ctx, []uint{})
	s.Error(err)
}

func (s *BillServiceTest) TestValidateAmountError() {
	invalidBill := &bill.DTO{
		State:          bill.Created,
		ProjectName:    "测试项目",
		ProjectAddress: "测试地址",
		TotalAmount:    2000.00,
		OrderDate:      new(time.Time),
		Details: []bill.DetailDTO{{
			Device:    "测试设备",
			UnitPrice: 1000.00,
			Quantity:  1,
			Subtotal:  1500.00,
		}},
	}

	_, err := s.srv.Create(s.Ctx, invalidBill)
	s.Error(err)
	s.Contains(err.Error(), "明细金额有误")

	invalidBill2 := &bill.DTO{
		State:          bill.Created,
		ProjectName:    "测试项目",
		ProjectAddress: "测试地址",
		TotalAmount:    1500.00,
		OrderDate:      new(time.Time),
		Details: []bill.DetailDTO{{
			Device:    "测试设备",
			UnitPrice: 1000.00,
			Quantity:  1,
			Subtotal:  1000.00,
		}},
	}

	_, err = s.srv.Create(s.Ctx, invalidBill2)
	s.Error(err)
	s.Contains(err.Error(), "总金额有误")
}

func (s *BillServiceTest) TestCreateWithExistingID() {
	newBill := &bill.DTO{
		ID:             123,
		State:          bill.Created,
		ProjectName:    "测试项目",
		ProjectAddress: "测试地址",
		TotalAmount:    2000.00,
		OrderDate:      new(time.Time),
		Details: []bill.DetailDTO{{
			Device:    "测试设备",
			UnitPrice: 1000.00,
			Quantity:  2,
			Subtotal:  2000.00,
		}},
	}

	_, err := s.srv.Create(s.Ctx, newBill)
	s.Error(err)
	s.Contains(err.Error(), "单据 ID 自动生成")
}

func (s *BillServiceTest) TestUpdateWithEmptyID() {
	newBill := &bill.DTO{
		State:          bill.Created,
		ProjectName:    "测试项目",
		ProjectAddress: "测试地址",
		TotalAmount:    2000.00,
		OrderDate:      new(time.Time),
		Details: []bill.DetailDTO{{
			Device:    "测试设备",
			UnitPrice: 1000.00,
			Quantity:  2,
			Subtotal:  2000.00,
		}},
	}

	_, err := s.srv.Update(s.Ctx, newBill)
	s.Error(err)
	s.Contains(err.Error(), "单据 ID 为空")
}

func (s *BillServiceTest) TestUpdateNonExistentBill() {
	newBill := &bill.DTO{
		ID:             999999,
		State:          bill.Created,
		ProjectName:    "测试项目",
		ProjectAddress: "测试地址",
		TotalAmount:    2000.00,
		OrderDate:      new(time.Time),
		Details: []bill.DetailDTO{{
			Device:    "测试设备",
			UnitPrice: 1000.00,
			Quantity:  2,
			Subtotal:  2000.00,
		}},
	}

	_, err := s.srv.Update(s.Ctx, newBill)
	s.Error(err)
	s.Contains(err.Error(), "单据不存在")
}

func (s *BillServiceTest) TestFindNonExistentID() {
	_, err := s.App.Bill.Query.FindByID(s.Ctx, 999999)
	s.Error(err)
	s.Contains(err.Error(), "单据不存在")
}

func (s *BillServiceTest) TestDeleteNonCreatedState() {
	created := s.create()
	_, err := s.srv.Process(s.Ctx, []uint{created.ID})
	s.NoError(err)

	res, err := s.srv.Delete(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Equal(0, res.SuccessCount)
	s.Equal(1, res.FailCount)
	s.False(res.Results[0].Success)
	s.Contains(res.Results[0].Message, "非创建状态不能删除")
}

func (s *BillServiceTest) TestAssignAndUnassign() {
	created := s.create()
	s.Len(created.Assignees, 1)
	s.Equal(s.UserID, created.Assignees[0].ID)

	res, err := s.srv.Assign(s.Ctx, []uint{created.ID}, []uint{})
	s.NoError(err)
	s.Equal(1, res.SuccessCount)
	s.Empty(s.load(created.ID).Assignees)

	res, err = s.srv.Assign(s.Ctx, []uint{created.ID}, []uint{s.UserID, s.UserID})
	s.NoError(err)
	s.Equal(1, res.SuccessCount)
	s.Len(s.load(created.ID).Assignees, 1)
	s.Equal(s.UserID, s.load(created.ID).Assignees[0].ID)
}

func (s *BillServiceTest) TestAssignRejectedAfterProcessed() {
	created := s.create()
	_, err := s.srv.Process(s.Ctx, []uint{created.ID})
	s.NoError(err)
	now := time.Now()
	_, err = s.srv.Processed(s.Ctx, []uint{created.ID}, &now)
	s.NoError(err)

	res, err := s.srv.Assign(s.Ctx, []uint{created.ID}, []uint{})
	s.NoError(err)
	s.Equal(0, res.SuccessCount)
	s.Contains(res.Results[0].Message, "只有新建或处理中的单据才能指派")
}

// TestAssignRejectsDisabledUser 负责人必须是启用用户。
func (s *BillServiceTest) TestAssignRejectsDisabledUser() {
	created := s.create()
	disabled := s.createUser("disabledAssignUser")
	s.NoError(s.App.Security.Authenticate.Disable(s.Ctx, disabled.ID))

	_, err := s.srv.Assign(s.Ctx, []uint{created.ID}, []uint{disabled.ID})
	s.Error(err)
	s.Contains(err.Error(), "指派用户不存在或已禁用")
}

// TestDataScopeByAssignee 非管理员只能读写指派给自己的单据。
func (s *BillServiceTest) TestDataScopeByAssignee() {
	adminBill := s.create()

	userID, userCtx := s.createUserContext("scopeUser")
	userBill := s.createAs(userCtx, "普通用户项目")

	_, err := s.App.Bill.Query.FindByID(userCtx, adminBill.ID)
	s.Error(err)
	s.Contains(err.Error(), "无权访问该服务单")

	found, err := s.App.Bill.Query.FindByID(userCtx, userBill.ID)
	s.NoError(err)
	s.Equal(userBill.ID, found.ID)

	page, err := s.App.Bill.Query.FindByParam(userCtx, &bill.QueryParam{
		PageIndex: new(0),
		PageSize:  new(10),
	})
	s.NoError(err)
	s.Equal(1, page.TotalCount)
	for _, item := range page.Items {
		s.Len(item.Assignees, 1)
		s.Equal(userID, item.Assignees[0].ID)
	}

	res, err := s.srv.Assign(userCtx, []uint{adminBill.ID}, []uint{userID})
	s.NoError(err)
	s.Equal(0, res.SuccessCount)
	s.Contains(res.Results[0].Message, "无权访问该服务单")
}

func (s *BillServiceTest) load(id uint) *bill.DTO {
	found, err := s.App.Bill.Query.FindByID(s.Ctx, id)
	s.Require().NoError(err)
	return found
}

func (s *BillServiceTest) createUser(name string) *user.DTO {
	created, err := s.App.User.Create(s.Ctx, &user.DTO{
		Username: name,
		Password: "User123456",
		Roles:    []security.RoleDTO{{Code: "USER"}},
		Name:     "普通用户",
	})
	s.Require().NoError(err)
	return created
}

func (s *BillServiceTest) createUserContext(name string) (uint, context.Context) {
	created := s.createUser(name)
	full, err := s.App.Security.Authenticate.LoadUserById(s.Ctx, created.ID)
	s.Require().NoError(err)
	return created.ID, security.SetUserToCtx(s.Ctx, full)
}

func (s *BillServiceTest) createAs(ctx context.Context, projectName string) *bill.DTO {
	dto := &bill.DTO{
		State:          bill.Created,
		ProjectName:    projectName,
		ProjectAddress: "测试地址",
		TotalAmount:    100.00,
		OrderDate:      new(time.Time),
		Details: []bill.DetailDTO{{
			Device:    "测试设备",
			UnitPrice: 100.00,
			Quantity:  1,
			Subtotal:  100.00,
		}},
	}
	created, err := s.srv.Create(ctx, dto)
	s.Require().NoError(err)
	return created
}

// BillStatServiceTest 服务单统计服务集成测试
type BillStatServiceTest struct {
	BaseSuite
	srv     *bill.Service
	statSrv *bill.StatisticService
}

func TestBillStatService(t *testing.T) {
	suite.Run(t, new(BillStatServiceTest))
}

func (s *BillStatServiceTest) SetupSuite() {
	s.BaseSuite.SetupSuite()
	s.srv, s.statSrv = s.App.Bill.Service, s.App.Bill.Statistic
}

func (s *BillStatServiceTest) SetupTest() {
	s.BaseSuite.SetupTest()
	// 月度金额统计带缓存，逐个用例前清空，避免脏数据串扰
	s.App.Cache.Clear()
}

func (s *BillStatServiceTest) TestCountBillsByState() {
	createdCount, processingCount := 2, 1

	before, err := s.statSrv.CountBillsByState(s.Ctx)
	s.NoError(err)

	for range createdCount {
		_, err := s.srv.Create(s.Ctx, s.newBill(1000))
		s.NoError(err)
	}
	for range processingCount {
		billDTO, err := s.srv.Create(s.Ctx, s.newBill(2000))
		s.NoError(err)
		_, err = s.srv.Process(s.Ctx, []uint{billDTO.ID})
		s.NoError(err)
	}

	after, err := s.statSrv.CountBillsByState(s.Ctx)
	s.NoError(err)
	s.Equal((*before)["CREATED"]+createdCount, (*after)["CREATED"])
	s.Equal((*before)["PROCESSING"]+processingCount, (*after)["PROCESSING"])
	s.Equal((*before)["PROCESSED"], (*after)["PROCESSED"])
}

// TestSumAmountByMonth 只统计处理完成/完成状态，并按处理完成月份聚合。
func (s *BillStatServiceTest) TestSumAmountByMonth() {
	now := time.Now()
	otherMonth := now.AddDate(0, 0, -40)

	before, err := s.statSrv.SumAmountByMonth(s.Ctx)
	s.NoError(err)
	beforeMap := monthSumToMap(before)

	s.createProcessedBill(1000, now)
	s.createProcessedBill(2000, otherMonth)
	s.App.Cache.Clear()

	after, err := s.statSrv.SumAmountByMonth(s.Ctx)
	s.NoError(err)
	afterMap := monthSumToMap(after)
	s.Len(after, 12)
	s.InDelta(3000.0, positiveDeltaSum(beforeMap, afterMap), 0.001)
	s.Equal(2, positiveDeltaCount(beforeMap, afterMap))
}

// newBill 构建金额合法的新建单据
func (s *BillStatServiceTest) newBill(total float64) *bill.DTO {
	return &bill.DTO{
		State:          bill.Created,
		ProjectName:    "统计测试项目",
		ProjectAddress: "测试地址",
		TotalAmount:    total,
		OrderDate:      new(time.Now()),
		Details: []bill.DetailDTO{
			{
				Device:    "测试设备",
				UnitPrice: total,
				Quantity:  1,
				Subtotal:  total,
			},
		},
	}
}

// createProcessedBill 创建并将单据推进到“处理完成”状态，processedDate 写入完成日期
func (s *BillStatServiceTest) createProcessedBill(total float64, processedDate time.Time) *bill.DTO {
	billDTO, err := s.srv.Create(s.Ctx, s.newBill(total))
	s.NoError(err)
	_, err = s.srv.Process(s.Ctx, []uint{billDTO.ID})
	s.NoError(err)
	date := processedDate
	_, err = s.srv.Processed(s.Ctx, []uint{billDTO.ID}, &date)
	s.NoError(err)
	return billDTO
}

func monthSumToMap(rows []result.MonthSumAmount) map[string]float64 {
	m := make(map[string]float64, len(rows))
	for _, row := range rows {
		m[row.Month] = row.Amount
	}
	return m
}

func positiveDeltaSum(before, after map[string]float64) float64 {
	sum := 0.0
	for month, amount := range after {
		if delta := amount - before[month]; delta > 0 {
			sum += delta
		}
	}
	return sum
}

func positiveDeltaCount(before, after map[string]float64) int {
	count := 0
	for month, amount := range after {
		if amount-before[month] > 0 {
			count++
		}
	}
	return count
}

// BillAttachTest 服务单↔附件关联测试
type BillAttachTest struct {
	BaseSuite
	attachSrv *attach.Service
	srv       *bill.Service
}

func TestBillAttach(t *testing.T) {
	suite.Run(t, new(BillAttachTest))
}

func (s *BillAttachTest) SetupSuite() {
	s.BaseSuite.SetupSuite()
	s.attachSrv = s.App.Attach.Service
	s.srv = s.App.Bill.Service
}

func (s *BillAttachTest) upload(name string) attach.DTO {
	headers, err := s.UploadFileHeaders(name, "attach content")
	s.NoError(err)
	attaches, err := s.attachSrv.Upload(s.Ctx, bill.AttachNamespace, headers)
	s.NoError(err)
	s.Len(attaches, 1)
	return attaches[0]
}

func (s *BillAttachTest) newBillDTO(attachments ...attach.DTO) *bill.DTO {
	return &bill.DTO{
		ProjectName:    "附件关联测试项目",
		ProjectAddress: "测试地址",
		TotalAmount:    100.00,
		OrderDate:      new(time.Now()),
		Attachments:    attachments,
		Details: []bill.DetailDTO{
			{
				Device:    "测试设备",
				UnitPrice: 100.00,
				Quantity:  1,
				Subtotal:  100.00,
			},
		},
	}
}

// TestAttachRelation 新增时提交附件并建立关联
func (s *BillAttachTest) TestAttachRelation() {
	attachment := s.upload("服务单附件.txt")
	s.Positive(attachment.ID)

	created, err := s.srv.Create(s.Ctx, s.newBillDTO(attachment))
	s.NoError(err)
	s.Len(created.Attachments, 1)

	created.Attachments = nil
	updated, err := s.srv.Update(s.Ctx, created)
	s.NoError(err)
	s.Empty(updated.Attachments)

	var remaining int64
	s.NoError(s.Tx.Raw("select count(*) from attachment where id = ?", attachment.ID).Scan(&remaining).Error)
	s.Zero(remaining)
}

// TestCommittedAttachCannotBeReused 已提交的附件不能被另一张单据复用
func (s *BillAttachTest) TestCommittedAttachCannotBeReused() {
	created, err := s.srv.Create(s.Ctx, s.newBillDTO(s.upload("已提交附件.txt")))
	s.NoError(err)
	s.Len(created.Attachments, 1)

	_, err = s.srv.Create(s.Ctx, s.newBillDTO(created.Attachments[0]))
	s.Error(err)
	s.Contains(err.Error(), "附件不存在或已被提交")
}
