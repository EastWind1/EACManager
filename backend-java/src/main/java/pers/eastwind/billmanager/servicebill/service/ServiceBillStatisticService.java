package pers.eastwind.billmanager.servicebill.service;

import org.springframework.cache.annotation.Cacheable;
import org.springframework.stereotype.Service;
import pers.eastwind.billmanager.common.model.MonthAmountRow;
import pers.eastwind.billmanager.common.model.MonthSumAmount;
import pers.eastwind.billmanager.servicebill.model.ServiceBillState;
import pers.eastwind.billmanager.servicebill.model.ServiceBillStateCount;
import pers.eastwind.billmanager.servicebill.repository.ServiceBillStatisticRepository;

import java.math.BigDecimal;
import java.time.Instant;
import java.time.YearMonth;
import java.time.ZoneId;
import java.util.*;

@Service
public class ServiceBillStatisticService {
    public static final String AMOUNT_STAT_CACHE = "serviceBill";

    private final ServiceBillStatisticRepository serviceBillStatisticRepository;
    private final ServiceBillQueryService queryService;

    public ServiceBillStatisticService(ServiceBillStatisticRepository serviceBillStatisticRepository,
                                       ServiceBillQueryService queryService) {
        this.serviceBillStatisticRepository = serviceBillStatisticRepository;
        this.queryService = queryService;
    }

    public Map<ServiceBillState, Long> countBillsByState() {
        Map<ServiceBillState, Long> stateCountMap = new HashMap<>();
        for (ServiceBillStateCount row : serviceBillStatisticRepository.countByState(queryService.getScopeUserId())) {
            stateCountMap.put(row.state(), row.count());
        }
        return stateCountMap;
    }


    @Cacheable(value = AMOUNT_STAT_CACHE, key = "'sumReceiveAmountByMonth_' + @serviceBillQueryService.getScopeUserId()")
    public List<MonthSumAmount> sumReceiveAmountByMonth() {

        YearMonth now = YearMonth.now();
        ZoneId zone = ZoneId.systemDefault();
        Instant start = now.minusMonths(11).atDay(1).atStartOfDay(zone).toInstant();
        Instant end = now.plusMonths(1).atDay(1).atStartOfDay(zone).toInstant();
        List<MonthAmountRow> results = serviceBillStatisticRepository.sumAmountByStateGroupByMonth(
                List.of(ServiceBillState.PROCESSED, ServiceBillState.FINISHED),
                start, end, queryService.getScopeUserId());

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
        List<MonthSumAmount> res = new ArrayList<>(12);
        for (var entry : map.entrySet()) {
            res.add(new MonthSumAmount(entry.getKey().toString(), entry.getValue()));
        }
        res.sort(Comparator.comparing(MonthSumAmount::month));
        return res;
    }
}
