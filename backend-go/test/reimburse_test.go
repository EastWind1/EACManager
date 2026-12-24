package test

import (
	"backend-go/internal/attach"
	"backend-go/internal/reimburse"
	"backend-go/pkg/result"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// ReimburseServiceTest 报销单动作集成测试
type ReimburseServiceTest struct {
	BaseSuite
	srv      *reimburse.Service
	query    *reimburse.QueryService
	testReim *reimburse.DTO
}

func TestReimburseService(t *testing.T) {
	suite.Run(t, new(ReimburseServiceTest))
}

func (s *ReimburseServiceTest) SetupSuite() {
	s.BaseSuite.SetupSuite()
	s.srv = s.App.Reimburse.Service
	s.query = s.App.Reimburse.Query
}

func (s *ReimburseServiceTest) SetupTest() {
	s.BaseSuite.SetupTest()
	s.testReim = &reimburse.DTO{
		Summary:       "测试报销",
		TotalAmount:   1000.00,
		ReimburseDate: new(time.Now()),
		Remark:        "测试备注",
		Details: []reimburse.DetailDTO{
			{
				Name:   "明细项目",
				Amount: 1000.00,
			},
		},
	}
}

func (s *ReimburseServiceTest) create() *reimburse.DTO {
	created, err := s.srv.Create(s.Ctx, s.testReim)
	s.Require().NoError(err)
	return created
}

func (s *ReimburseServiceTest) load(id uint) *reimburse.DTO {
	found, err := s.query.FindByID(s.Ctx, id)
	s.Require().NoError(err)
	return found
}

func (s *ReimburseServiceTest) TestCreate() {
	created := s.create()

	s.NotZero(created.ID)
	s.NotEmpty(created.Number)
	s.Equal(reimburse.Created, created.State)
}

// TestCreateWithDuplicateNumber 手填单号必须唯一。
func (s *ReimburseServiceTest) TestCreateWithDuplicateNumber() {
	s.testReim.Number = "RDUP" + strconv.FormatInt(time.Now().UnixNano(), 10)
	s.create()

	_, err := s.srv.Create(s.Ctx, s.testReim)
	s.Error(err)
	s.Contains(err.Error(), "单据编号已存在")
}

// TestCreateWithUnsafeNumber 单号参与导出目录拼接，必须拒绝路径字符。
func (s *ReimburseServiceTest) TestCreateWithUnsafeNumber() {
	for _, number := range []string{"BAD/NUM", `BAD\NUM`, ".."} {
		dto := &reimburse.DTO{
			Number:        number,
			Summary:       "非法单号报销",
			TotalAmount:   100.00,
			ReimburseDate: new(time.Now()),
			Details: []reimburse.DetailDTO{{
				Name:   "明细",
				Amount: 100.00,
			}},
		}
		_, err := s.srv.Create(s.Ctx, dto)
		s.Error(err, "单号 %q 应被拒绝", number)
	}
}

func (s *ReimburseServiceTest) TestFindByParam() {
	for i := range 3 {
		reim := &reimburse.DTO{
			Summary:       "测试报销" + strconv.Itoa(i),
			TotalAmount:   1000.00,
			ReimburseDate: new(time.Time),
			Remark:        "测试备注" + strconv.Itoa(i),
			Details: []reimburse.DetailDTO{
				{
					Name:   "明细项目" + strconv.Itoa(i),
					Amount: 1000.00,
				},
			},
		}
		_, err := s.srv.Create(s.Ctx, reim)
		s.NoError(err)
	}

	queryParam := &reimburse.QueryParam{
		Summary:   "测试报销",
		PageIndex: new(0),
		PageSize:  new(10),
	}
	res, err := s.query.FindByParam(s.Ctx, queryParam)
	s.NoError(err)
	s.GreaterOrEqual(res.TotalCount, 3)
}

// TestPaginationBounds 分页参数越界必须报错，超过上限则按上限裁剪。
func (s *ReimburseServiceTest) TestPaginationBounds() {
	_, err := s.query.FindByParam(s.Ctx, &reimburse.QueryParam{
		PageIndex: new(-1),
		PageSize:  new(10),
	})
	s.Error(err)

	_, err = s.query.FindByParam(s.Ctx, &reimburse.QueryParam{
		PageIndex: new(0),
		PageSize:  new(0),
	})
	s.Error(err)

	res, err := s.query.FindByParam(s.Ctx, &reimburse.QueryParam{
		PageIndex: new(0),
		PageSize:  new(1000),
	})
	s.NoError(err)
	s.Equal(result.MaxPageSize, res.PageSize)
}

func (s *ReimburseServiceTest) TestUpdate() {
	created := s.create()

	created.Summary = "更新后的摘要"
	created.TotalAmount = 2000.00
	updated, err := s.srv.Update(s.Ctx, created)
	s.NoError(err)
	s.Equal("更新后的摘要", updated.Summary)
	s.Equal(2000.00, updated.TotalAmount)
}

func (s *ReimburseServiceTest) TestDelete() {
	created := s.create()

	deleteResult, err := s.srv.Delete(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Equal(1, deleteResult.SuccessCount)
	s.Equal(0, deleteResult.FailCount)

	_, err = s.query.FindByID(s.Ctx, created.ID)
	s.Error(err)

	var detailCount int64
	s.NoError(s.Tx.Table("reimburse_detail").Where("reimbursement_id = ?", created.ID).Count(&detailCount).Error)
	s.Zero(detailCount)
}

// TestStateMachine 覆盖全部合法流转。
func (s *ReimburseServiceTest) TestStateMachine() {
	created := s.create()
	s.Equal(reimburse.Created, created.State)

	_, err := s.srv.Process(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Equal(reimburse.Processing, s.load(created.ID).State)

	_, err = s.srv.Finish(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Equal(reimburse.Finished, s.load(created.ID).State)

	_, err = s.srv.CancelFinish(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Equal(reimburse.Processing, s.load(created.ID).State)

	_, err = s.srv.CancelProcess(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Equal(reimburse.Created, s.load(created.ID).State)
}

// TestInvalidStateTransitions 状态机只能按固定顺序前进或回退一格。
func (s *ReimburseServiceTest) TestInvalidStateTransitions() {
	cases := []struct {
		name    string
		prepare func(id uint)
		call    func(id uint) (*result.ActionsResult[uint, any], error)
		message string
	}{
		{
			name:    "重复提交",
			prepare: func(id uint) { _, _ = s.srv.Process(s.Ctx, []uint{id}) },
			call:    func(id uint) (*result.ActionsResult[uint, any], error) { return s.srv.Process(s.Ctx, []uint{id}) },
			message: "非创建状态不能提交",
		},
		{
			name:    "新建直接完成",
			call:    func(id uint) (*result.ActionsResult[uint, any], error) { return s.srv.Finish(s.Ctx, []uint{id}) },
			message: "非处理状态不能完成",
		},
		{
			name:    "新建取消处理",
			call:    func(id uint) (*result.ActionsResult[uint, any], error) { return s.srv.CancelProcess(s.Ctx, []uint{id}) },
			message: "非处理中状态不能取消",
		},
		{
			name:    "新建取消完成",
			call:    func(id uint) (*result.ActionsResult[uint, any], error) { return s.srv.CancelFinish(s.Ctx, []uint{id}) },
			message: "非完成状态不能取消",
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

func (s *ReimburseServiceTest) TestFindNonExistentRecord() {
	_, err := s.query.FindByID(s.Ctx, 999999)
	s.Error(err)
	s.Contains(err.Error(), "单据不存在")
}

func (s *ReimburseServiceTest) TestUpdateWithInvalidID() {
	invalidReim := &reimburse.DTO{
		ID:      0,
		Summary: "无效ID的更新",
	}
	_, err := s.srv.Update(s.Ctx, invalidReim)
	s.Error(err)
}

func (s *ReimburseServiceTest) TestDeleteInvalidState() {
	created := s.create()
	_, err := s.srv.Process(s.Ctx, []uint{created.ID})
	s.NoError(err)

	deleteResult, err := s.srv.Delete(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.Equal(0, deleteResult.SuccessCount)
	s.Equal(1, deleteResult.FailCount)
	s.False(deleteResult.Results[0].Success)
	s.Contains(deleteResult.Results[0].Message, "非创建状态不能删除")
}

// TestEmptyIDsRejected 所有批量动作和导出都必须拒绝空 ID 列表。
func (s *ReimburseServiceTest) TestEmptyIDsRejected() {
	cases := map[string]func() (*result.ActionsResult[uint, any], error){
		"delete":        func() (*result.ActionsResult[uint, any], error) { return s.srv.Delete(s.Ctx, []uint{}) },
		"process":       func() (*result.ActionsResult[uint, any], error) { return s.srv.Process(s.Ctx, []uint{}) },
		"finish":        func() (*result.ActionsResult[uint, any], error) { return s.srv.Finish(s.Ctx, []uint{}) },
		"cancelProcess": func() (*result.ActionsResult[uint, any], error) { return s.srv.CancelProcess(s.Ctx, []uint{}) },
		"cancelFinish":  func() (*result.ActionsResult[uint, any], error) { return s.srv.CancelFinish(s.Ctx, []uint{}) },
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

func (s *ReimburseServiceTest) TestExportNonExistentRecords() {
	_, err := s.srv.Export(s.Ctx, []uint{999999})
	s.Error(err)
}

func (s *ReimburseServiceTest) TestExport() {
	created := s.create()

	path, err := s.srv.Export(s.Ctx, []uint{created.ID})
	s.NoError(err)
	s.NotEmpty(path)
}

// ReimburseStatServiceTest 报销单统计服务集成测试
type ReimburseStatServiceTest struct {
	BaseSuite
	srv     *reimburse.Service
	query   *reimburse.QueryService
	statSrv *reimburse.StatisticService
}

func TestReimburseStatService(t *testing.T) {
	suite.Run(t, new(ReimburseStatServiceTest))
}

func (s *ReimburseStatServiceTest) SetupSuite() {
	s.BaseSuite.SetupSuite()
	s.srv = s.App.Reimburse.Service
	s.query = s.App.Reimburse.Query
	s.statSrv = s.App.Reimburse.Statistic
}

func (s *ReimburseStatServiceTest) SetupTest() {
	s.BaseSuite.SetupTest()
	// 月度金额统计带缓存，逐个用例前清空，避免脏数据串扰
	s.App.Cache.Clear()
}

func (s *ReimburseStatServiceTest) TestCountReimburseByState() {
	createdCount, processingCount, finishedCount := 2, 1, 1

	before, err := s.statSrv.CountReimburseByState(s.Ctx)
	s.NoError(err)

	for range createdCount {
		_, err := s.srv.Create(s.Ctx, s.newReimburseAt(1000, time.Now()))
		s.NoError(err)
	}
	for range processingCount {
		dto, err := s.srv.Create(s.Ctx, s.newReimburseAt(2000, time.Now()))
		s.NoError(err)
		_, err = s.srv.Process(s.Ctx, []uint{dto.ID})
		s.NoError(err)
	}
	for range finishedCount {
		dto, err := s.srv.Create(s.Ctx, s.newReimburseAt(3000, time.Now()))
		s.NoError(err)
		_, err = s.srv.Process(s.Ctx, []uint{dto.ID})
		s.NoError(err)
		_, err = s.srv.Finish(s.Ctx, []uint{dto.ID})
		s.NoError(err)
	}

	after, err := s.statSrv.CountReimburseByState(s.Ctx)
	s.NoError(err)
	s.Equal((*before)["CREATED"]+createdCount, (*after)["CREATED"])
	s.Equal((*before)["PROCESSING"]+processingCount, (*after)["PROCESSING"])
	s.Equal((*before)["FINISHED"]+finishedCount, (*after)["FINISHED"])
}

// TestSumAmountByMonth 按报销日期所在月份聚合金额。
func (s *ReimburseStatServiceTest) TestSumAmountByMonth() {
	now := time.Now()
	otherMonth := now.AddDate(0, 0, -40)

	before, err := s.statSrv.SumAmountByMonth(s.Ctx)
	s.NoError(err)
	beforeMap := monthSumToMap(before)

	_, err = s.srv.Create(s.Ctx, s.newReimburseAt(1000, now))
	s.NoError(err)
	_, err = s.srv.Create(s.Ctx, s.newReimburseAt(2000, otherMonth))
	s.NoError(err)
	s.App.Cache.Clear()

	after, err := s.statSrv.SumAmountByMonth(s.Ctx)
	s.NoError(err)
	afterMap := monthSumToMap(after)
	s.Len(after, 12)
	s.InDelta(3000.0, positiveDeltaSum(beforeMap, afterMap), 0.001)
	s.Equal(2, positiveDeltaCount(beforeMap, afterMap))
}

// newReimburseAt 构建金额合法的报销单，报销日期由调用方指定
func (s *ReimburseStatServiceTest) newReimburseAt(total float64, date time.Time) *reimburse.DTO {
	return &reimburse.DTO{
		Summary:       "统计测试报销",
		TotalAmount:   total,
		ReimburseDate: &date,
		Remark:        "统计测试备注",
		Details: []reimburse.DetailDTO{
			{
				Name:   "报销项目",
				Amount: total,
			},
		},
	}
}

// ReimburseAttachTest 报销单↔附件关联测试
type ReimburseAttachTest struct {
	BaseSuite
	attachSrv *attach.Service
	srv       *reimburse.Service
	query     *reimburse.QueryService
}

func TestReimburseAttach(t *testing.T) {
	suite.Run(t, new(ReimburseAttachTest))
}

func (s *ReimburseAttachTest) SetupSuite() {
	s.BaseSuite.SetupSuite()
	s.attachSrv = s.App.Attach.Service
	s.srv = s.App.Reimburse.Service
	s.query = s.App.Reimburse.Query
}

func (s *ReimburseAttachTest) upload(name string) attach.DTO {
	headers, err := s.UploadFileHeaders(name, "attach content")
	s.NoError(err)
	attaches, err := s.attachSrv.Upload(s.Ctx, reimburse.AttachNamespace, headers)
	s.NoError(err)
	s.Len(attaches, 1)
	return attaches[0]
}

func (s *ReimburseAttachTest) newReimburseDTO(attachments ...attach.DTO) *reimburse.DTO {
	return &reimburse.DTO{
		Summary:       "附件关联测试报销",
		TotalAmount:   100.00,
		ReimburseDate: new(time.Now()),
		Attachments:   attachments,
		Details: []reimburse.DetailDTO{
			{
				Name:   "测试明细",
				Amount: 100.00,
			},
		},
	}
}

// TestAttachRelation 新增时提交附件并建立关联，移除后连带清理文件记录。
func (s *ReimburseAttachTest) TestAttachRelation() {
	attachment := s.upload("报销单附件.txt")
	created, err := s.srv.Create(s.Ctx, s.newReimburseDTO(attachment))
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

// TestCommittedAttachCannotBeReused 已提交的附件不能被另一张单据复用。
func (s *ReimburseAttachTest) TestCommittedAttachCannotBeReused() {
	created, err := s.srv.Create(s.Ctx, s.newReimburseDTO(s.upload("已提交附件.txt")))
	s.NoError(err)
	s.Len(created.Attachments, 1)

	_, err = s.srv.Create(s.Ctx, s.newReimburseDTO(created.Attachments[0]))
	s.Error(err)
	s.Contains(err.Error(), "附件不存在或已被提交")
}
