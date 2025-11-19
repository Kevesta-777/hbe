package repository

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"

	. "roomres/api/model"

	"github.com/jinzhu/gorm"
)

type UserRepository struct {
	BaseRepository
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	rep := &UserRepository{}
	rep.Db = db
	return rep
}

func (m *UserRepository) FindUsers(searchItem *UserSearch) (users []*User, count int, err error) {
	db := m.GetConnection()

	whereBuffer := &bytes.Buffer{}

	queryStr := searchItem.Query
	offset := searchItem.Offset
	limit := searchItem.Limit

	agencyId := searchItem.FilterList.AgencyId
	status := searchItem.FilterList.Status

	res := db.Model(&User{})
	res = res.Select(`users.*, agencies.name as agencyname`).Joins(`left join agencies on agencies.id = users.agency_id`)

	whereStr := ""
	var args []interface{}

	if queryStr != "" {
		whereBuffer.WriteString(`(UPPER(users.firstname||' '||users.lastname) like ? or UPPER(users.username) like ? or users.phone like ?)`)
		args = append(args, "%"+strings.ToUpper(queryStr)+"%")
		args = append(args, "%"+strings.ToUpper(queryStr)+"%")
		args = append(args, "%"+queryStr+"%")
	} else {
		if agencyId > 0 {
			whereBuffer.WriteString("users.agency_id = ?")
			args = append(args, agencyId)
		} else {
			whereBuffer.WriteString("1=1")
		}

		whereBuffer.WriteString(" and ")
		whereBuffer.WriteString("users.status = ?")
		args = append(args, status)
	}

	whereStr = fmt.Sprintf("%s", whereBuffer.String())

	err = res.Where(whereStr, args...).Count(&count).Error

	if err != nil {
		return
	}

	if count > 0 {
		err = res.Order("users.id DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&users).Error
		return
	}

	if queryStr == "" {
		return nil, 0, nil
	}
	whereBuffer = &bytes.Buffer{}
	args = []interface{}{}
	whereBuffer.WriteString("to_tsvector('english', users.id || ' ' ||  users.username || ' ' ||  users.firstname || ' ' ||  users.lastname) @@ to_tsquery('english', ?)")
	whereStr = fmt.Sprintf("%s", whereBuffer.String())

	trimmedQuery := strings.TrimSpace(queryStr)
	splitQuery := strings.Fields(trimmedQuery)
	queryPiped := strings.Join(splitQuery, " | ")

	err = res.Where(whereStr, queryPiped).Count(&count).Error
	if count > 0 && err == nil {
		err = res.Order("users.id DESC").Limit(limit).Offset(offset).Where(whereStr, queryPiped).Find(&users).Error
	}
	return
}

func (m *UserRepository) FindUsersByFilter(searchItem *UserSearch) (users []*User, count int, err error) {
	db := m.GetConnection()

	query := searchItem.Query
	offset := searchItem.Offset
	limit := searchItem.Limit
	field := searchItem.Field

	if _, err := strconv.Atoi(query); err == nil {
		if field == "agency" {
			err = db.Model(&User{}).Where("agency_id = ?", query).Count(&count).Error
		}

		if err == nil {
			err = db.Order("id DESC").Limit(limit).Offset(offset).Where("agency_id = ?", query).Find(&users).Error
		}
	} else {
		log.Print("agencyId must be int", err)
	}

	return
}

func (m *UserRepository) Find(id int) (user *User, err error) {
	db := m.GetConnection()
	res := db.Model(&User{})
	res = res.Select(`users.*, agencies.name as agencyname, user_sale_tier.name as user_sale_tier_name`).Joins(`left join agencies on agencies.id = users.agency_id left join user_sale_tier on user_sale_tier.id = users.user_sale_tier_id`)
	u := &User{}
	err = res.First(u, id).Error

	return u, err
}

func (m *UserRepository) FindByName(username string) (user *User, err error) {
	db := m.GetConnection()
	u := &User{}
	err = db.Where("status = 1 and username = ?", username).First(u).Error
	err = json.Unmarshal([]byte(u.UserSettingsJson), &u.UserSettings)
	if err != nil {
		log.Print("2222", err)
	}

	if u.UserSettings != nil && u.UserSettings.AvatarJson != "" {
		err := json.Unmarshal([]byte(u.UserSettings.AvatarJson), &u.UserSettings.Avatar)
		if err != nil {
			log.Print("3333", err)
		}
	}
	return u, err
}

func (m *UserRepository) FindByEmail(email string) (user *User, err error) {
	db := m.GetConnection()
	u := &User{}
	err = db.Where("status = 1 and email = ?", email).First(u).Error
	return u, err
}

func (m *UserRepository) Create(user *User) (err error) {
	db := m.GetConnection()
	err = db.Create(user).Error
	return
}

func (m *UserRepository) Update(user *User) (err error) {
	db := m.GetConnection()
	err = db.Save(user).Error
	return
}

func (m *UserRepository) UpdateUserRole(user *User) (err error) {
	role := user.Role
	status := user.Status
	agencyId := user.AgencyId
	userSaleTierId := user.UserSaleTierId
	db := m.GetConnection()

	err = db.Exec(`update users set role = ?, status = ?, agency_id = ?, user_sale_tier_id = ? where id = ?`, role, status, agencyId, userSaleTierId, user.Id).Error

	return
}

func (m *UserRepository) Delete(id int) (err error) {
	db := m.GetConnection()
	u := &User{}
	err = db.First(u, id).Error
	err = db.Delete(u).Error
	return
}
