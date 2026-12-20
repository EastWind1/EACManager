package pers.eastwind.billmanager.reimburse.service;

import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.cache.Cache;
import org.springframework.cache.CacheManager;
import pers.eastwind.billmanager.common.BaseServiceTest;
import pers.eastwind.billmanager.common.model.MonthSumAmount;
import pers.eastwind.billmanager.reimburse.model.ReimburseDTO;
import pers.eastwind.billmanager.reimburse.model.ReimburseDetailDTO;
import pers.eastwind.billmanager.reimburse.model.ReimburseState;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;

/**
 * ReimburseStatisticService 统计功能集成测试
 */
class ReimburseStatisticServiceTest extends BaseServiceTest {

    private static final String AMOUNT_STAT_CACHE = ReimburseStatisticService.AMOUNT_STAT_CACHE;
    @Autowired
    private ReimburseQueryService queryService;
    @Autowired
    private ReimburseActionService actionService;
    @Autowired
    private ReimburseStatisticService reimburseStatisticService;
    @Autowired
    private CacheManager cacheManager;

    private static Map<String, BigDecimal> toMonthMap(List<MonthSumAmount> rows) {
        Map<String, BigDecimal> map = new HashMap<>();
        for (MonthSumAmount row : rows) {
            map.put(row.month(), row.amount());
        }
        return map;
    }

    private static BigDecimal positiveDeltaSum(Map<String, BigDecimal> before, Map<String, BigDecimal> after) {
        BigDecimal sum = BigDecimal.ZERO;
        for (Map.Entry<String, BigDecimal> entry : after.entrySet()) {
            BigDecimal base = before.getOrDefault(entry.getKey(), BigDecimal.ZERO);
            if (entry.getValue().compareTo(base) > 0) {
                sum = sum.add(entry.getValue().subtract(base));
            }
        }
        return sum;
    }

    private static int positiveDeltaCount(Map<String, BigDecimal> before, Map<String, BigDecimal> after) {
        int count = 0;
        for (Map.Entry<String, BigDecimal> entry : after.entrySet()) {
            BigDecimal base = before.getOrDefault(entry.getKey(), BigDecimal.ZERO);
            if (entry.getValue().compareTo(base) > 0) {
                count++;
            }
        }
        return count;
    }

    /**
     * 金额统计带缓存，测量前清空保证读到最新数据
     */
    private void evictStatCache() {
        Cache cache = cacheManager.getCache(AMOUNT_STAT_CACHE);
        if (cache != null) {
            // RedisCache.clear() 可能异步执行，测试里用 invalidate() 保证立即失效
            cache.invalidate();
        }
    }

    @Test
    @DisplayName("按状态统计报销单数量")
    void shouldCountReimburseByState() {
        evictStatCache();
        Map<ReimburseState, Long> before = reimburseStatisticService.countReimburseByState();

        createReimburse(new BigDecimal("1000.00"), ReimburseState.CREATED);
        createReimburse(new BigDecimal("2000.00"), ReimburseState.PROCESSING);
        createReimburse(new BigDecimal("3000.00"), ReimburseState.FINISHED);

        evictStatCache();
        Map<ReimburseState, Long> after = reimburseStatisticService.countReimburseByState();

        assertEquals(before.getOrDefault(ReimburseState.CREATED, 0L) + 1, after.get(ReimburseState.CREATED));
        assertEquals(before.getOrDefault(ReimburseState.PROCESSING, 0L) + 1, after.get(ReimburseState.PROCESSING));
        assertEquals(before.getOrDefault(ReimburseState.FINISHED, 0L) + 1, after.get(ReimburseState.FINISHED));
    }

    @Test
    @DisplayName("按月统计报销金额，且分布在不同月份")
    void shouldSumAmountByMonth() {
        Instant now = Instant.now();
        Instant otherMonth = Instant.now().minusSeconds(40L * 24 * 3600);

        evictStatCache();
        List<MonthSumAmount> before = reimburseStatisticService.sumAmountByMonth();
        Map<String, BigDecimal> beforeMap = toMonthMap(before);

        // 两张报销单分别落在当前月与更早的月份，金额为 1000 / 2000
        createReimburseAt(new BigDecimal("1000.00"), now);
        createReimburseAt(new BigDecimal("2000.00"), otherMonth);

        evictStatCache();
        List<MonthSumAmount> after = reimburseStatisticService.sumAmountByMonth();
        Map<String, BigDecimal> afterMap = toMonthMap(after);

        // 只有新增的两个月份产生正向增量，合计恰好为 3000
        assertEquals(0, positiveDeltaSum(beforeMap, afterMap).compareTo(new BigDecimal("3000.00")));
        assertEquals(2, positiveDeltaCount(beforeMap, afterMap));

        // 统计结果不为空，且重复调用不报错
        assertNotNull(after);
        assertEquals(12, after.size());
        List<MonthSumAmount> cached = reimburseStatisticService.sumAmountByMonth();
        assertEquals(after.size(), cached.size());
    }

    /**
     * 创建报销单并推进到指定状态
     */
    private ReimburseDTO createReimburse(BigDecimal total, ReimburseState targetState) {
        ReimburseDTO created = actionService.create(createRawReimburse(total, Instant.now()));
        List<Integer> ids = List.of(created.getId());
        if (targetState == ReimburseState.PROCESSING || targetState == ReimburseState.FINISHED) {
            actionService.process(ids);
            if (targetState == ReimburseState.FINISHED) {
                actionService.finish(ids);
            }
        }
        return queryService.findFullById(created.getId());
    }

    /**
     * 创建报销单，指定报销日期
     */
    private ReimburseDTO createReimburseAt(BigDecimal total, Instant date) {
        return actionService.create(createRawReimburse(total, date));
    }

    private ReimburseDTO createRawReimburse(BigDecimal total, Instant date) {
        ReimburseDTO reimbursement = new ReimburseDTO();
        reimbursement.setSummary("统计测试报销");
        reimbursement.setTotalAmount(total);
        reimbursement.setReimburseDate(date);
        reimbursement.setRemark("统计测试备注");

        ReimburseDetailDTO detail = new ReimburseDetailDTO();
        detail.setName("报销项目");
        detail.setAmount(total);
        reimbursement.setDetails(List.of(detail));
        reimbursement.setAttachments(new ArrayList<>());
        return reimbursement;
    }
}
