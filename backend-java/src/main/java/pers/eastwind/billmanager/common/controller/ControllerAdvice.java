package pers.eastwind.billmanager.common.controller;

import jakarta.persistence.OptimisticLockException;
import jakarta.validation.ConstraintViolationException;
import lombok.extern.slf4j.Slf4j;
import org.jspecify.annotations.NonNull;
import org.springframework.core.MethodParameter;
import org.springframework.core.io.Resource;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.data.core.PropertyReferenceException;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.http.server.ServerHttpRequest;
import org.springframework.http.server.ServerHttpResponse;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.servlet.mvc.method.annotation.ResponseBodyAdvice;
import pers.eastwind.billmanager.common.exception.BizException;
import pers.eastwind.billmanager.common.exception.FileOpException;
import pers.eastwind.billmanager.common.model.Result;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.json.JsonMapper;

/**
 * RestController 增强, 包装响应体
 */
@Slf4j
@RestControllerAdvice
public class ControllerAdvice implements ResponseBodyAdvice<Object> {
    private final JsonMapper jsonMapper;

    public ControllerAdvice(JsonMapper jsonMapper) {
        this.jsonMapper = jsonMapper;
    }

    /**
     * 除文件下载，对响应进行包装
     */
    @Override
    public boolean supports(MethodParameter returnType, @NonNull Class converterType) {
        return returnType.getMethod() != null && returnType.getMethod().getReturnType() != Resource.class;
    }

    @Override
    public Object beforeBodyWrite(Object body, @NonNull MethodParameter returnType, @NonNull MediaType selectedContentType, @NonNull Class selectedConverterType, @NonNull ServerHttpRequest request, @NonNull ServerHttpResponse response) {
        // 避免二次处理, 不处理文件下载
        if (body instanceof Result || body instanceof Resource) {
            return body;
        }
        // 处理 String, String 内部由特定转换器处理，期望返回为 String，若直接返回 Result 会报类型转换错误
        if (body instanceof String) {
            try {
                response.getHeaders().setContentType(MediaType.APPLICATION_JSON);
                return jsonMapper.writeValueAsString(Result.ok(body));
            } catch (JacksonException e) {
                throw new IllegalStateException("序列化失败", e);
            }
        }
        return Result.ok(body);
    }

    @ExceptionHandler(OptimisticLockException.class)
    @ResponseStatus(HttpStatus.INTERNAL_SERVER_ERROR)
    public Result<Object> handleOptimisticLockException(OptimisticLockException e) {
        log.warn("数据已被更改", e);
        return Result.error("数据已被更改，请稍后刷新重试");
    }

    @ExceptionHandler(MethodArgumentNotValidException.class)
    @ResponseStatus(HttpStatus.BAD_REQUEST)
    public Result<Object> handleValidationException(MethodArgumentNotValidException e) {
        String message = e.getBindingResult().getAllErrors().stream()
                .findFirst()
                .map(error -> error.getDefaultMessage())
                .orElse("参数校验失败");
        return Result.error(message);
    }

    @ExceptionHandler(ConstraintViolationException.class)
    @ResponseStatus(HttpStatus.BAD_REQUEST)
    public Result<Object> handleConstraintViolation(ConstraintViolationException e) {
        String message = e.getConstraintViolations().stream()
                .findFirst()
                .map(violation -> violation.getMessage())
                .orElse("参数校验失败");
        return Result.error(message);
    }

    /**
     * 唯一约束冲突。
     */
    @ExceptionHandler(DataIntegrityViolationException.class)
    @ResponseStatus(HttpStatus.BAD_REQUEST)
    public Result<Object> handleDataIntegrityViolation(DataIntegrityViolationException e) {
        log.warn("唯一约束冲突: {}", e.getMostSpecificCause().getMessage());
        return Result.error("数据已存在或违反唯一约束");
    }

    /**
     * 非法的排序字段。
     */
    @ExceptionHandler(PropertyReferenceException.class)
    @ResponseStatus(HttpStatus.BAD_REQUEST)
    public Result<Object> handlePropertyReference(PropertyReferenceException e) {
        log.warn("非法的排序字段: {}", e.getPropertyName());
        return Result.error("排序字段不合法: " + e.getPropertyName());
    }

    @ExceptionHandler(BizException.class)
    @ResponseStatus(HttpStatus.BAD_REQUEST)
    public Result<Object> handleBizException(BizException e) {
        if (e.getCause() != null) {
            log.error("业务处理异常: {}", e.getMessage(), e);
        } else if (log.isDebugEnabled()) {
            log.warn("业务异常: {}", e.getMessage(), e);
        } else {
            log.warn("业务异常: {}", e.getMessage());
        }
        return Result.error(e.getMessage());
    }

    @ExceptionHandler(FileOpException.class)
    @ResponseStatus(HttpStatus.INTERNAL_SERVER_ERROR)
    public Result<Object> handleBizException(FileOpException e) {
        log.error(e.getMessage(), e);
        return Result.error("文件操作异常");
    }
}
