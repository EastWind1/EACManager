package middleware

import (
	"backend-go/pkg/errs"
	"backend-go/pkg/result"
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

func logError(msg string, stack []byte) {
	if len(stack) == 0 {
		log.Errorf("%v", msg)
		return
	}
	log.Errorf("%v\n%s", msg, stack)
}

func ErrorHandler() fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		var bizError *errs.BizError
		var authError *errs.AuthError
		var unauthError *errs.UnauthError
		var fileOpError *errs.FileOpError

		status := fiber.StatusInternalServerError
		message := "内部异常"
		switch {
		case errors.As(err, &bizError):
			status = fiber.StatusBadRequest
			message = bizError.Error()
		case errors.As(err, &authError):
			status = fiber.StatusForbidden
			message = authError.Error()
		case errors.As(err, &unauthError):
			status = fiber.StatusUnauthorized
			message = unauthError.Error()
		case errors.As(err, &fileOpError):
			message = fileOpError.ErrorWithoutPath()
		}

		if errs.IsBusinessError(err) {
			log.Warnf("%v", err.Error())
		} else {
			// 其他未处理异常由 recover 打印 panic 栈，普通错误在此补采集堆栈
			logError(err.Error(), errs.GetStack(err))
		}
		return c.Status(status).JSON(result.Error[any](message))
	}
}
