package action

import (
	"fmt"
	"roomres/utils"

	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type BookingerrorAction struct {
	Context                echo.Context
	BookingerrorRepository *repository.BookingerrorRepository
}

func NewBookingerrorAction(context echo.Context) *BookingerrorAction {
	return &BookingerrorAction{
		Context:                context,
		BookingerrorRepository: repository.NewBookingerrorRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *BookingerrorAction) GetBookingerrors(searchItem *BookingerrorSearch) (bookingerrors []*Bookingerror, totalCount int, err error) {

	bookingerrors, totalCount, err = m.BookingerrorRepository.FindBookingerrors(searchItem)

	if searchItem.UserView == false {
		return bookingerrors, totalCount, err
	} else {
		rawerrors := []*Bookingerror{}
		for _, bookingerror := range bookingerrors {
			if bookingerror.ResponseMessage[:1] == "{" {
				jsonerror := utils.ParsingJsonErrorMsg(bookingerror.ResponseMessage)
				bookingerror.ResponseMessage = jsonerror.ErrorCode + ": " + jsonerror.ErrorMessage
			} else if bookingerror.ResponseMessage[:1] == "<" {
				xmlerror := utils.ParsingXmlErrorMsg(bookingerror.ResponseMessage)
				bookingerror.ResponseMessage = ""
				for _, errorMsg := range xmlerror.ErrorMessages {
					bookingerror.ResponseMessage = bookingerror.ResponseMessage + errorMsg
				}
			}
			rawerrors = append(rawerrors, bookingerror)
		}

		return rawerrors, totalCount, err
	}
}

func (m *BookingerrorAction) GetBookingerror(getItem *BookingerrorGet) (*Bookingerror, error) {

	bookingerror, err := m.BookingerrorRepository.Find(getItem)
	fmt.Println("----->", bookingerror, err)
	if err != nil {
		return nil, err
	}
	if bookingerror == nil {
		return nil, nil
	}
	if getItem.UserView == false {
		return bookingerror, nil
	} else {
		if bookingerror.ResponseMessage[:1] == "{" {
			jsonerror := utils.ParsingJsonErrorMsg(bookingerror.ResponseMessage)
			bookingerror.ResponseMessage = jsonerror.ErrorCode + ": " + jsonerror.ErrorMessage
		} else if bookingerror.ResponseMessage[:1] == "<" {
			xmlerror := utils.ParsingXmlErrorMsg(bookingerror.ResponseMessage)
			bookingerror.ResponseMessage = ""
			for _, errorMsg := range xmlerror.ErrorMessages {
				bookingerror.ResponseMessage = bookingerror.ResponseMessage + errorMsg
			}
		}
		return bookingerror, nil
	}
}

func (m *BookingerrorAction) CreateBookingerror(bookingerror *Bookingerror) error {
	return m.BookingerrorRepository.Create(bookingerror)
}

func (m *BookingerrorAction) DeleteBookingerror(id int) error {
	return m.BookingerrorRepository.Delete(id)
}
