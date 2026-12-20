package pers.eastwind.billmanager.servicebill.service;

import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.cache.Cache;
import org.springframework.cache.CacheManager;
import pers.eastwind.billmanager.common.BaseServiceTest;
import pers.eastwind.billmanager.common.model.ActionsResult;
import pers.eastwind.billmanager.common.model.MonthSumAmount;
import pers.eastwind.billmanager.servicebill.model.ServiceBillDTO;
import pers.eastwind.billmanager.servicebill.model.ServiceBillDetailDTO;
import pers.eastwind.billmanager.servicebill.model.ServiceBillState;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;

/**
 * BillStatisticService 统计功能集成测试
 */
class ServiceBillStatisticServiceTest extends BaseServiceTest {

    private static final String AMOUNT_STAT_CACHE = ServiceBillStatisticService.AMOUNT_STAT_CACHE;
    @Autowired
    private ServiceBillActionService serviceBillActionService;
    @Autowired
    private ServiceBillQueryService queryService;
    @Autowired
    private ServiceBillStatisticService serviceBillStatisticService;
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
    @DisplayName("按状态统计服务单数量")
    void shouldCountBillsByState() {
        evictStatCache();
        Map<ServiceBillState, Long> before = serviceBillStatisticService.countBillsByState();

        createBill(new BigDecimal("1000.00"), ServiceBillState.CREATED);
        createBill(new BigDecimal("2000.00"), ServiceBillState.PROCESSING);
        createBill(new BigDecimal("3000.00"), ServiceBillState.PROCESSED);

        evictStatCache();
        Map<ServiceBillState, Long> after = serviceBillStatisticService.countBillsByState();

        assertEquals(before.getOrDefault(ServiceBillState.CREATED, 0L) + 1, after.get(ServiceBillState.CREATED));
        assertEquals(before.getOrDefault(ServiceBillState.PROCESSING, 0L) + 1, after.get(ServiceBillState.PROCESSING));
        assertEquals(before.getOrDefault(ServiceBillState.PROCESSED, 0L) + 1, after.get(ServiceBillState.PROCESSED));
        assertEquals(before.getOrDefault(ServiceBillState.FINISHED, 0L), after.getOrDefault(ServiceBillState.FINISHED, 0L));
    }

    @Test
    @DisplayName("按月统计处理完成的金额，且分布在不同月份")
    void shouldSumReceiveAmountByMonth() {
        Instant now = Instant.now();
        Instant otherMonth = Instant.now().minusSeconds(40L * 24 * 3600);

        evictStatCache();
        List<MonthSumAmount> before = serviceBillStatisticService.sumReceiveAmountByMonth();
        Map<String, BigDecimal> beforeMap = toMonthMap(before);

        // 两张处理完成单据分别落在当前月与更早的月份，金额为 1000 / 2000
        createProcessedBill(new BigDecimal("1000.00"), now);
        createProcessedBill(new BigDecimal("2000.00"), otherMonth);

        evictStatCache();
        List<MonthSumAmount> after = serviceBillStatisticService.sumReceiveAmountByMonth();
        Map<String, BigDecimal> afterMap = toMonthMap(after);

        // 只有新增的两个月份产生正向增量，合计恰好为 3000
        assertEquals(0, positiveDeltaSum(beforeMap, afterMap).compareTo(new BigDecimal("3000.00")));
        assertEquals(2, positiveDeltaCount(beforeMap, afterMap));

        // 统计结果不为空，且重复调用不报错
        assertNotNull(after);
        assertEquals(12, after.size());
        List<MonthSumAmount> cached = serviceBillStatisticService.sumReceiveAmountByMonth();
        assertEquals(after.size(), cached.size());
    }

    /**
     * 创建服务单并推进到指定状态
     */
    private ServiceBillDTO createBill(BigDecimal total, ServiceBillState targetState) {
        ServiceBillDTO created = createRawBill(total);
        List<Integer> ids = List.of(created.getId());
        if (targetState == ServiceBillState.PROCESSING) {
            serviceBillActionService.process(ids);
        } else if (targetState == ServiceBillState.PROCESSED || targetState == ServiceBillState.FINISHED) {
            serviceBillActionService.process(ids);
            serviceBillActionService.processed(ids, Instant.now());
            if (targetState == ServiceBillState.FINISHED) {
                serviceBillActionService.finish(ids, Instant.now());
            }
        }
        return queryService.findFullById(created.getId());
    }

    /**
     * 创建服务单并推进到“处理完成”，指定处理完成日期
     */
    private ServiceBillDTO createProcessedBill(BigDecimal total, Instant processedDate) {
        ServiceBillDTO created = createRawBill(total);
        List<Integer> ids = List.of(created.getId());
        ActionsResult<Integer, Void> processResult = serviceBillActionService.process(ids);
        assertEquals(1, processResult.getSuccessCount());
        serviceBillActionService.processed(ids, processedDate);
        return queryService.findFullById(created.getId());
    }

    private ServiceBillDTO createRawBill(BigDecimal total) {
        ServiceBillDTO bill = new ServiceBillDTO();
        bill.setState(ServiceBillState.CREATED);
        bill.setProjectName("统计测试项目");
        bill.setProjectAddress("测试地址");
        bill.setTotalAmount(total);
        bill.setOrderDate(Instant.now());

        ServiceBillDetailDTO detail = new ServiceBillDetailDTO();
        detail.setDevice("测试设备");
        detail.setUnitPrice(total);
        detail.setQuantity(BigDecimal.ONE);
        detail.setSubtotal(total);

        bill.setDetails(List.of(detail));
        bill.setAttachments(new ArrayList<>());
        return serviceBillActionService.create(bill);
    }
}
