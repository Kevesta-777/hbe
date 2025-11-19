package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	uuid "github.com/satori/go.uuid"
)

type TableMeta struct {
	TableName  string `gorm:"column:table_name"`
	ColumnName string `gorm:"column:column_name"`
	DataType   string `gorm:"column:data_type"`
}

type NewKey struct {
	NewKey int `gorm:"column:newkey"`
}

type IMetaRepository interface {
	CreateCopyRecordQuery(tableName string, pkField string, pkSequence string, originPk int, newPk int) (error, string, int)
	CopyItinerary(itineraryId int, templateName string) (error, *Itinerary)
	CopyItineraryQuota(quotaId int, agencyId int) (error, *ItineraryQuota)
}

type MetaRepository struct {
	BaseRepository
}

func NewMetaRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *MetaRepository {

	rep := &MetaRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *MetaRepository) GetNextSeq(pkSequence string) int {
	var newKey NewKey
	query := fmt.Sprintf(`select nextval('%s'::regclass) as newkey`, pkSequence)

	ormDb := m.GetConnection()
	notFound := ormDb.Raw(query).First(&newKey).RecordNotFound()
	if notFound {
		return 0
	} else {
		return newKey.NewKey
	}
}

func (m *MetaRepository) CreateCopyRecordQuery(tableName string, pkField string, pkSequence string, originPk int, newPk int) (error, string, int) {

	ormDb := m.GetConnection()

	metas := []*TableMeta{}

	err := ormDb.Raw(`SELECT table_name, column_name, data_type 
					FROM 
						information_schema.columns
					WHERE 
					table_name = ?`, tableName).Find(&metas).Error
	if err == nil {
		fieldsExceptPk := []string{}
		for _, meta := range metas {
			if meta.ColumnName != pkField {
				fieldsExceptPk = append(fieldsExceptPk, meta.ColumnName)
			}
		}

		if newPk > 0 {
			query := `insert into ` + tableName + ` (` + pkField + `,` + strings.Join(fieldsExceptPk, ",") + `)
						select %d,` + strings.Join(fieldsExceptPk, ",") + ` from ` + tableName + ` where ` + pkField + ` = %d`
			return nil, fmt.Sprintf(query, newPk, originPk), newPk
		} else {
			nextPk := m.GetNextSeq(pkSequence)
			if nextPk > 0 {
				query := `insert into ` + tableName + ` (` + pkField + `,` + strings.Join(fieldsExceptPk, ",") + `)
							select %d,` + strings.Join(fieldsExceptPk, ",") + ` from ` + tableName + ` where ` + pkField + ` = %d`
				return nil, fmt.Sprintf(query, nextPk, originPk), nextPk
			} else {
				return errors.New("math: square root of negative number"), "", 0
			}
		}
	} else {
		return err, "", 0
	}
}

func (m *MetaRepository) CopyItinerary(itineraryId int, templateName string) (error, *Itinerary) {

	ormDb := m.GetConnection()

	tx := ormDb.Begin()

	err, copyItineraryStr, nextPk := m.CreateCopyRecordQuery("itinerary", "id", "itinerary_id_seq", itineraryId, 0)
	if err != nil {
		return err, nil
	}

	//fmt.Println("copyItineraryStr", copyItineraryStr, nextPk)

	errDB := tx.Exec(copyItineraryStr)
	if errDB.Error != nil {
		return errDB.Error, nil
	}

	msg, _ := json.Marshal(errDB)
	fmt.Println("msg", string(msg))

	//update status
	var itinerary Itinerary
	err = tx.Where("id=?", nextPk).First(&itinerary).Error
	if err != nil {
		return err, nil
	}

	itinerary.Status = ItineraryStatusTemplate
	itinerary.Code = strings.ToUpper(templateName)
	itinerary.ActionId = ""

	err = tx.Save(&itinerary).Error
	if err != nil {
		return err, nil
	}

	//copy all bookings
	var bookings []*Booking
	err = tx.Where("itinerary_id=?", itineraryId).Find(&bookings).Error
	if err != nil {
		return err, nil
	}

	for _, booking := range bookings {
		err, copyBookingStr, nextPk := m.CreateCopyRecordQuery("bookings", "id", "bookings_id_seq", booking.BookingId, 0)
		if err != nil {
			return err, nil
		}

		//fmt.Println("copyBookingStr", copyBookingStr, nextPk)

		errDB := tx.Exec(copyBookingStr)
		if errDB.Error != nil {
			return errDB.Error, nil
		}

		var newBooking Booking
		err = tx.Where("id=?", nextPk).First(&newBooking).Error
		if err != nil {
			return err, nil
		}

		newBooking.Status = BookingStatusItineraryTemplate
		newBooking.BookingGroupCode = strings.ToUpper(templateName)
		newBooking.ItineraryId = itinerary.Id
		newBooking.ActionId = ""
		newBooking.BookingGroupCode = itinerary.Code

		err = tx.Save(&newBooking).Error
		if err != nil {
			return err, nil
		}

		if newBooking.ProductTypeId == 2 {
			err, copyBookingStr, nextPk := m.CreateCopyRecordQuery("transfer_bookings", "id", "bookings_id_seq", booking.BookingId, nextPk)
			if err != nil {
				return err, nil
			}

			//fmt.Println("copyTransferBookingStr", copyBookingStr, nextPk)

			errDB := tx.Exec(copyBookingStr)
			if errDB.Error != nil {
				return errDB.Error, nil
			}

			var newTransferBooking TransferBooking
			err = tx.Where("id=?", nextPk).First(&newTransferBooking).Error
			if err != nil {
				return err, nil
			}

			newTransferBooking.Status = BookingStatusItineraryTemplate
			newTransferBooking.ItineraryId = itinerary.Id
			newTransferBooking.ItineraryCode = strings.ToUpper(templateName)

			err = tx.Save(&newTransferBooking).Error
			if err != nil {
				return err, nil
			}
		}
	}

	tx.Commit()

	return nil, &itinerary
}

func (m *MetaRepository) CopyItineraryQuota(quotaId int, agencyId int) (error, *ItineraryQuota) {

	ormDb := m.GetConnection()

	tx := ormDb.Begin()

	err, copyItineraryQuotaStr, nextPk := m.CreateCopyRecordQuery("itinerary_quota", "id", "itinerary_quota_seq", quotaId, 0)
	if err != nil {
		return err, nil
	}

	errDB := tx.Exec(copyItineraryQuotaStr)
	if errDB.Error != nil {
		return errDB.Error, nil
	}

	msg, _ := json.Marshal(errDB)
	fmt.Println("msg", string(msg))

	//update status
	var itineraryQuota ItineraryQuota
	err = tx.Where("id=?", nextPk).First(&itineraryQuota).Error
	if err != nil {
		return err, nil
	}

	itineraryQuota.AgencyId = agencyId
	itineraryQuota.CustomerLikes = 0
	itineraryQuota.CustomerViews = 0
	itineraryQuota.QuotaGuid = fmt.Sprintf("%s", uuid.Must(uuid.NewV4()))
	err = tx.Save(&itineraryQuota).Error
	if err != nil {
		return err, nil
	}

	tx.Commit()

	return nil, &itineraryQuota
}
