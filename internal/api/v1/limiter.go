package v1

import (
	"net/http"

	"github.com/AdenierOsorto/go-api-limiter/internal/api/v1/dto"
	"github.com/labstack/echo/v4"
	"github.com/sanservices/apicore/helper"
	"github.com/sanservices/apilogger/v2"
)

func (h *Handler) GetOverload(c echo.Context) error {
	ctx := c.Request().Context()
	params := dto.PostOverloadRS{}

	err := helper.DecodeBody(c, &params.Body)
	if err != nil {
		apilogger.Errorf(ctx, apilogger.LogCatUnmarshalReq, `error="%s"`, err.Error())
		return helper.RespondError(c, http.StatusBadRequest, err)
	}

	err = h.validate.Struct(params)
	if err != nil {
		apilogger.Errorf(ctx, apilogger.LogCatInputValidation, `error="%s"`, err.Error())
		return helper.RespondError(c, http.StatusBadRequest, err)
	}

	overload := params.ToConvertPostOverload()

	err = h.service.PostOverload(ctx, overload)

	if err != nil {
		apilogger.Error(ctx, apilogger.LogCatServiceOutput, err)
		return helper.RespondError(c, http.StatusInternalServerError, err)
	}

	return helper.RespondOk(c, "OK")
}

func (h *Handler) PostOverload(c echo.Context) error {
	ctx := c.Request().Context()
	params := dto.PostOverloadRS{}

	err := helper.DecodeBody(c, &params.Body)
	if err != nil {
		apilogger.Errorf(ctx, apilogger.LogCatUnmarshalReq, `error="%s"`, err.Error())
		return helper.RespondError(c, http.StatusBadRequest, err)
	}

	err = h.validate.Struct(params)
	if err != nil {
		apilogger.Errorf(ctx, apilogger.LogCatInputValidation, `error="%s"`, err.Error())
		return helper.RespondError(c, http.StatusBadRequest, err)
	}

	overload := params.ToConvertPostOverload()

	err = h.service.PostOverload(ctx, overload)

	if err != nil {
		apilogger.Error(ctx, apilogger.LogCatServiceOutput, err)
		return helper.RespondError(c, http.StatusInternalServerError, err)
	}

	return helper.RespondOk(c, "OK")
}

func (h *Handler) PostOverloadSteps(c echo.Context) error {
	ctx := c.Request().Context()
	params := dto.PostOverloadRS{}

	err := helper.DecodeBody(c, &params.Body)
	if err != nil {
		apilogger.Errorf(ctx, apilogger.LogCatUnmarshalReq, `error="%s"`, err.Error())
		return helper.RespondError(c, http.StatusBadRequest, err)
	}

	err = h.validate.Struct(params)
	if err != nil {
		apilogger.Errorf(ctx, apilogger.LogCatInputValidation, `error="%s"`, err.Error())
		return helper.RespondError(c, http.StatusBadRequest, err)
	}

	overload := params.ToConvertPostOverload()

	err = h.service.PostOverload(ctx, overload)

	if err != nil {
		apilogger.Error(ctx, apilogger.LogCatServiceOutput, err)
		return helper.RespondError(c, http.StatusInternalServerError, err)
	}

	return helper.RespondOk(c, "OK")
}

func (h *Handler) PostReadAndAsyncFile(c echo.Context) error {
	ctx := c.Request().Context()
	params := dto.PostReadAndAsyncFileRS{}

	err := helper.DecodeBody(c, &params.Body)
	if err != nil {
		apilogger.Errorf(ctx, apilogger.LogCatUnmarshalReq, `error="%s"`, err.Error())
		return helper.RespondError(c, http.StatusBadRequest, err)
	}

	err = h.validate.Struct(params)
	if err != nil {
		apilogger.Errorf(ctx, apilogger.LogCatInputValidation, `error="%s"`, err.Error())
		return helper.RespondError(c, http.StatusBadRequest, err)
	}

	fileAsync := params.ToConvertPostReadAndAsyncFile()

	err = h.service.PostReadAndAsyncFile(ctx, fileAsync)

	if err != nil {
		apilogger.Error(ctx, apilogger.LogCatServiceOutput, err)
		return helper.RespondError(c, http.StatusInternalServerError, err)
	}

	return helper.RespondOk(c, "OK")
}
