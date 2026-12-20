package pers.eastwind.billmanager.reimburse.service;

import org.springframework.cache.annotation.Cacheable;
import org.springframework.stereotype.Service;
import pers.eastwind.billmanager.common.model.MonthAmountRow;
import pers.eastwind.billmanager.common.model.MonthSumAmount;
import pers.eastwind.billmanager.reimburse.model.ReimburseState;
import pers.eastwind.billmanager.reimburse.model.ReimburseStateCount;
import pers.eastwind.billmanager.reimburse.repository.ReimburseStatisticRepository;

import java.math.BigDecimal;
import java.time.Instant;
import java.time.YearMonth;
import java.time.ZoneId;
import java.util.*;

@Service
public class ReimburseStatisticService {
    public static final String AMOUNT_STAT_CACHE = "reimburse-sumAmount";

    private final ReimburseStatisticRepository reimburseStatisticRepository;

    public ReimburseStatisticService(ReimburseStatisticRepository reimburseStatisticRepository) {
        this.reimburseStatisticRepository = reimburseStatisticRepository;
    }

    public Map<ReimburseState, Long> countReimburseByState() {
        Map<ReimburseState, Long> stateCountMap = new HashMap<>();
        for (ReimburseStateCount row : reimburseStatisticRepository.countByState()) {
            stateCountMap.put(row.state(), row.count());
        }
        return stateCountMap;
    }

    /**
     * 统计最近 12 个自然月的报销金额，缺失月份补 0。
     */
    @Cacheable(value = AMOUNT_STAT_CACHE)
    public List<MonthSumAmount> sumAmountByMonth() {
        YearMonth now = YearMonth.now();
        ZoneId zone = ZoneId.systemDefault();
        Instant start = now.minusMonths(11).atDay(1).atStartOfDay(zone).toInstant();
        Instant end = now.plusMonths(1).atDay(1).atStartOfDay(zone).toInstant();
        List<MonthAmountRow> results = reimburseStatisticRepository.sumAmountGroupByMonth(start, end);

        Map<YearMonth, BigDecimal> map = new HashMap<>();
        for (int i = 0; i < 12; i++) {
            map.put(now.minusMonths(i), BigDecimal.ZERO);
        }

        for (MonthAmountRow result : results) {
            YearMonth cur = YearMonth.of(result.year(), result.month());
            if (map.containsKey(cur)) {
                map.put(cur, result.amount());
            }
        }
        List<MonthSumAmount> rows = new ArrayList<>(12);
        for (var entry : map.entrySet()) {
            rows.add(new MonthSumAmount(entry.getKey().toString(), entry.getValue()));
        }
        rows.sort(Comparator.comparing(MonthSumAmount::month));
        return rows;
    }
}
