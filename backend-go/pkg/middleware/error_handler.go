package middleware

import (
	"backend-go/pkg/errs"
	"backend-go/pkg/result"
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

func logWithStack(logf func(string, ...any), msg string, stack []byte) {
	if len(stack) == 0 {
		logf("%v", msg)
		return
	}
	logf("%v\n%s", msg, stack)
}

func ErrorHandler() fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		if stackErr, ok := errors.AsType[errs.StackError](err); ok {
			logWithStack(log.Errorf, stackErr.Error(), stackErr.Stack())

			var bizError *errs.BizError
			var authError *errs.AuthError
			var unauthError *errs.UnauthError
			var fileOpError *errs.FileOpError
			switch {
			case errors.As(err, &bizError):
				return c.Status(fiber.StatusBadRequest).JSON(result.Error[any](bizError.Error()))
			case errors.As(err, &authError):
				return c.Status(fiber.StatusForbidden).JSON(result.Error[any](authError.Error()))
			case errors.As(err, &unauthError):
				return c.Status(fiber.StatusUnauthorized).JSON(result.Error[any](unauthError.Error()))
			case errors.As(err, &fileOpError):
				return c.Status(fiber.StatusInternalServerError).JSON(result.Error[any](fileOpError.ErrorWithoutPath()))
			}
		}

		// 其他未处理异常由 recover 打印 panic 栈，普通错误在此补采集堆栈
		logWithStack(log.Errorf, err.Error(), errs.GetStack(err))
		return c.Status(500).JSON(result.Error[any]("内部异常"))
	}
}
