package pers.eastwind.billmanager.common.exception;

import lombok.extern.slf4j.Slf4j;

/**
 * 业务异常
 * 仅在 DEBUG 日志级别下采集堆栈；包装底层异常时保留 cause 及其堆栈。
 */
@Slf4j
public class BizException extends RuntimeException {

    public BizException(String message) {
        super(message, null, false, log.isDebugEnabled());
    }

    public BizException(String message, Throwable cause) {
        super(message, cause);
    }
}
