package controller

import (
	"net/http"
	"strconv"

	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type ContentblockController struct {
	Context    echo.Context
	Controller *rrcontroller.ContentblockController
}

func NewContentblockController(context echo.Context, rrContext *rrcontext.Context) *ContentblockController {
	return &ContentblockController{
		Context:    context,
		Controller: rrcontroller.NewContentblockController(rrContext),
	}
}

func (m *ContentblockController) GetContentblocks() error {
	searchItem := &rrmodel.ContentblockSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	response := m.Controller.GetContentblocks(searchItem)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) GetContentblock() error {
	request := &rrmodel.Contentblock{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetContentblock(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) CreateContentblock() error {
	request := &rrmodel.Contentblock{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateContentblock(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) ContentblockIsExist() error {
	request := &rrmodel.ContentblockIsExist{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ContentblockIsExist(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) UpdateContentblock() error {
	request := &rrmodel.Contentblock{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateContentblock(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) DeleteContentblock() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Contentblock Id must be int")
	}

	if err := m.Controller.DeleteContentblock(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "This Contentblock can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}

func (m *ContentblockController) GetContentblockItem() error {
	request := &rrmodel.ContentblockItem{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetContentblockItem(request.Id)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) CreateContentblockItem() error {
	request := &rrmodel.ContentblockItem{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateContentblockItem(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) UpdateContentblockItem() error {
	request := &rrmodel.ContentblockItem{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateContentblockItem(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) DeleteContentblockItem() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "ContentblockItem Id must be int")
	}

	if err := m.Controller.DeleteContentblockItem(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "This ContentblockItem can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}

func (m *ContentblockController) GetContentblockAds() error {
	searchItem := &rrmodel.ContentblockAdSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 1000

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	response := m.Controller.GetContentblockAds(searchItem)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) GetContentblockAd() error {
	request := &rrmodel.ContentblockAd{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetContentblockAd(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) GetContentblockAdReport() error {
	request := &rrmodel.ContentblockAdReportRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetContentblockAdReport(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) CreateContentblockAd() error {
	request := &rrmodel.ContentblockAd{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateContentblockAd(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) UpdateContentblockAd() error {
	request := &rrmodel.ContentblockAd{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateContentblockAd(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ContentblockController) DeleteContentblockAd() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "ContentblockAd Id must be int")
	}

	if err := m.Controller.DeleteContentblockAd(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "This ContentblockAd can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}

func (m *ContentblockController) GetContentblockItemTypes() error {
	searchItem := &rrmodel.ContentblockItemTypeSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	response := m.Controller.GetContentblockItemTypes(searchItem)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
