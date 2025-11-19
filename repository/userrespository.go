package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

const (
	ROLE_AGENT_ADMIN     string = "agent-admin"
	ROLE_ADMIN           string = "admin"
	ROLE_AGENT           string = "agent"
	ROLE_ADMIN_SUPPORT   string = "admin-support"
	ROLE_FINANCE_SUPPORT string = "finance-support"
)

const (
	USER_STATUS_PENDING     int = 0
	USER_STATUS_APPROVED    int = 1
	USER_STATUS_INVITED     int = 2
	USER_STATUS_DELETED     int = 5
	USER_STATUS_DEACTIVATED int = 10
)

const (
	USER_STATUS_ACTIVE  int = 1
	USER_STATUS_ACTIVE2 int = 2
)

const (
	AGENT_NOT_AVAILABLE             int = -1
	AGENT_OUTOF_AGENCY              int = 1
	AGENT_INOF_AGENCY_NOT_ACTIVATED int = 2
	AGENT_INOF_AGENCY_ACTIVATED     int = 3
)

type User struct {
	Id               int    `gorm:"primary_key;column:id"`
	Status           int    `gorm:"column:status" json:"-"`
	UserName         string `gorm:"column:username" json:"-"`
	Password         string `gorm:"column:password" json:"-"`
	UserSettingsJson string `gorm:"column:settings" json:"-"`

	UserSettings *UserSettings `gorm:"-" json:"-"`

	FirstName     string `gorm:"column:firstname"`
	LastName      string `gorm:"column:lastname"`
	Email         string `gorm:"column:email"`
	AgencyId      int    `gorm:"column:agency_id"`
	Phone         string `gorm:"column:phone"`
	Role          string `gorm:"role"`
	AgentSettings int    `gorm:"agent_settings"`

	CreatedAt   time.Time      `gorm:"column:created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at"`
	ActivatedAt utils.NullTime `gorm:"column:activated"`

	LastPasswordChangeAt utils.NullTime `gorm:"column:last_password_change"`

	InviteToken  string         `gorm:"column:invite_token"`
	InviteSource sql.NullString `gorm:"column:invite_source"`
	InviteSent   utils.NullTime `gorm:"column:invite_sent"`

	LoyaltyTierLevelId   int       `gorm:"column:loyalty_tier_level_id"`
	LoyaltyTierLevelDate time.Time `gorm:"column:loyalty_tier_level_date"`

	LoyaltyAmountActive           float32 `gorm:"column:loyalty_amount_active"`
	LoyaltyAmountBonusActive      float32 `gorm:"column:loyalty_amount_bonus_active"`
	LoyaltyAmountRelocationActive float32 `gorm:"column:loyalty_amount_relocation_active"`
	LoyaltyAmountPending          float32 `gorm:"column:loyalty_amount_pending"`
	BookingsToNextTier            int     `gorm:"column:bookings_to_next_tier"`
	LoyaltyPointsExpireIn30Days   int     `gorm:"column:loyalty_points_expire_in_30_days"`

	LoyaltySegmentRowNum    int `gorm:"column:loyalty_seg_row_num"`
	LoyaltySegmentColumnNum int `gorm:"column:loyalty_seg_col_num"`

	Details         string       `gorm:"column:details"`
	UserDetails     *UserDetails `gorm:"-" json:"-"`
	PermissionsJson string       `gorm:"column:permissions"`

	PermissionObject *PermissionObject `gorm:"-"`

	BookTreshhold sql.NullInt64 `gorm:"column:book_treshold"`

	TotalNumberOfBookings int     `gorm:"total_number_of_bookings"`
	TotalRevenue          float32 `gorm:"total_revenue"`
}

func (m *User) TableName() string {
	return "users"
}

func (m *User) FullName() string {
	return fmt.Sprintf("%s %s", m.FirstName, m.LastName)
}

func (m *User) IsAdmin() bool {
	return utils.SetFuncIn(strings.ToLower(m.Role), []interface{}{ROLE_AGENT_ADMIN, ROLE_ADMIN, ROLE_ADMIN_SUPPORT, ROLE_FINANCE_SUPPORT})
}

func (m *User) IsAdminOnly() bool {
	return utils.SetFuncIn(strings.ToLower(m.Role), []interface{}{ROLE_ADMIN, ROLE_ADMIN_SUPPORT})
}

func (m *User) IsFinanceSupport() bool {
	return utils.SetFuncIn(strings.ToLower(m.Role), []interface{}{ROLE_FINANCE_SUPPORT})
}

const (
	AgentSettingsAllowManageInventory = 1 << iota
)

func (m *User) SettingsCheckAllowManageInventory() bool {
	return (m.AgentSettings & AgentSettingsAllowManageInventory) == AgentSettingsAllowManageInventory
}

type PermissionObject struct {
	Permissions []int `json:"p"`
}

type UserSettings struct {
	AvatarJson string      `json:"avatar,omitempty"`
	Avatar     *UserAvatar `json:"-"`
}

func (m *UserSettings) HasAvatar() bool {

	return m.Avatar != nil && m.Avatar.ImgUrl != ""
}

type UserAvatar struct {
	ImgUrl string `json:"url"`
}

type UserDetails struct {
	LoyaltyDetails *LoyaltyDetails `json:"loyaltyDetails,omitempty"`
}

type LoyaltyDetails struct {
	TopHotelIds []int `json:"topHotels"`
}

type IUserRepository interface {
	Get(id int) *User
	Save(user *User) *User
	UpdateInviteSentAt(user *User) *User
	UpdateActivatedAt(user *User) *User
	UpdateLoyaltyAmounts(user *User) *User
	UpdateLoyaltyTier(user *User) *User
	UpdateLoyaltyTierField(userId, loyaltyTierLevel int, loyaltyTierLevelDate time.Time) error
	UpdateBookingsToNextTier(userId, bookingsToNextTier int) error
	UpdateBehaviouralTierField(userId, behaviouraTierLevel int) error
	ListByAgencyId(agencyId int) []*User
	ListByAgencyIdWithAdmin(agencyId int) []*User
	SearchByUserName(agencyId int, status []int, query string) []*User
	ListByAgencyIdAndRole(agencyId int, roles []string) []*User
	UpdatePermission(user *User) *User
	UpdatePassword(user *User) error
	ListByUserName(email string) []*User
	ListByEmail(email string) []*User
	UpdateUserStatusByAgencyActivated(agencyId, profileId int) error
	GenerateInviteToken() string
	IsRegisteredtoAgency(agencyId int, email string) (int, int, string, int)
	UpdateAgentToActivate(agencyId, userId int, firstName string, lastName string, phone string) (bool, int)
	ListByInviteToken(inviteToken string) []*User
	UpdateUserStatus(agencyId, userId, status int) error
	UpdateDup(userId int, agencyId int) error
	UpdateEmail(userId int, agencyId int, email string) error
	UpdatePasswordAfterMfa(userId int, agencyId int, email string) error
	UpdateUserQuoteCounters()
	UpdateUserLoyaltyPointsEarned()
	UpdateUserLoyaltyPointsSpent()
	UpdateUserBookingStats()
	UpdateUserBookingStats90Days()
	UpdateUserBookingStats7Days()
	UpdateUserSinceLastBooking()
	UpdateLoyaltySegmentationRowCol(userId, rowNum, colNum int) error

	Encode(user *User) *User

	GetSilverSmallSearches(profileId, status int) int
	GetSilverMediumSearches(profileId, status int) int
	GetSilverLargeSearches(profileId, status int) int

	GetGoldSmallSearches(profileId, status int) int
	GetGoldMediumSearches(profileId, status int) int
	GetGoldLargeSearches(profileId, status int) int

	GetPlatinumSmallSearches(profileId, status int) int
	GetPlatinumMediumSearches(profileId, status int) int
	GetPlatinumLargeSearches(profileId, status int) int

	ChangeAgency(userId, agencyFromId, agencyToId int) error
	AutoAnonyUser(numberOfMonth int) error
}

type UserRepository struct {
	BaseRepository
}

func NewUserRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserRepository {

	rep := &UserRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UserRepository) Encode(user *User) *User {

	{

		b, err := json.Marshal(user.UserDetails)
		if err != nil {
			log.Print(err)
		} else {
			user.Details = string(b)
		}

	}

	if user.UserSettings != nil {

		if user.UserSettings.Avatar == nil {
			user.UserSettings.AvatarJson = ""
		} else {
			b, err := json.Marshal(user.UserSettings.Avatar)
			if err != nil {
				log.Print(err)
			} else {
				user.UserSettings.AvatarJson = string(b)
			}
		}
	}

	{

		b, err := json.Marshal(user.UserSettings)
		if err != nil {
			log.Print(err)
		} else {
			user.UserSettingsJson = string(b)
		}

	}

	{
		b, err := json.Marshal(user.PermissionObject)
		if err != nil {
			log.Print(err)
		} else {
			user.PermissionsJson = string(b)
		}
	}

	return user
}

func (m *UserRepository) Decode(user *User) *User {

	{
		err := json.Unmarshal([]byte(user.Details), &user.UserDetails)
		if err != nil {
			log.Print("1111", err)
		}
	}

	{
		{
			err := json.Unmarshal([]byte(user.UserSettingsJson), &user.UserSettings)
			if err != nil {
				log.Print("2222", err)
			}
		}

		{
			if user.UserSettings != nil && user.UserSettings.AvatarJson != "" {
				err := json.Unmarshal([]byte(user.UserSettings.AvatarJson), &user.UserSettings.Avatar)
				if err != nil {
					log.Print("3333", err)
				}
			}
		}
	}

	{
		err := json.Unmarshal([]byte(user.PermissionsJson), &user.PermissionObject)
		if err != nil {
			log.Print("4444", err)
		}
	}

	return user
}

func (m *UserRepository) Get(id int) *User {

	ormDb := m.GetConnection()

	var user User

	if ormDb.First(&user, id).RecordNotFound() {
		return nil
	} else {

		m.Decode(&user)

		return &user
	}
}

func (m *UserRepository) Save(user *User) *User {

	ormDb := m.GetConnection()

	m.Encode(user)

	if user.Id == 0 {

		ormDb.Create(user)
	} else {

		ormDb.Save(user)
	}

	return user

}

func (m *UserRepository) UpdateUserStatusByAgencyActivated(agencyId, profileId int) (err error) {

	ormDb := m.GetConnection()

	currentDate := time.Now().UTC()
	currentLocalDate := utils.GetLocalProfileTime(profileId, currentDate)

	err = ormDb.Exec(`update users set status = ?, activated = ? where role in ('agent', 'agent-admin') and status = ? and agency_id = ?`,
		USER_STATUS_APPROVED, currentLocalDate, USER_STATUS_PENDING, agencyId).Error

	return
}

func (m *UserRepository) AutoAnonyUser(numberOfMonth int) (err error) {

	ormDb := m.GetConnection()
	thresholdDate := time.Now().AddDate(0, -numberOfMonth, 0)
	formattedDate := thresholdDate.Format("2006-01-02") // Format the date as YYYY-MM-DD

	fmt.Println("Threshold Date:", formattedDate)

	err = ormDb.Exec(`
		UPDATE users
		SET firstname = 'XYZ', lastname = 'Agent', phone = '123456'
		FROM agencies
		WHERE 
			users.agency_id = agencies.id
			AND users.status IN (0, 10, 5)
			AND agencies.profile_id = 2
			AND users.created_at < ?
	   	    AND (
				users.firstname != 'XYZ' OR
				users.lastname != 'Agent' OR
				users.phone != '123456'
			);
	`, formattedDate).Error

	if err != nil {
		fmt.Println("Error executing query:", err)
	}
	return err

}

func (m *UserRepository) ListByAgencyId(agencyId int) []*User {

	ormDb := m.GetConnection()

	var users []*User

	ormDb.Where(`agency_id = ?`, agencyId).Find(&users)

	return users
}

func (m *UserRepository) ListByAgencyIdWithAdmin(agencyId int) []*User {

	ormDb := m.GetConnection()

	var users []*User

	ormDb.Where(`agency_id = ? and role = 'admin'`, agencyId).Find(&users)

	return users
}

func (m *UserRepository) SearchByUserName(agencyId int, status []int, query string) []*User {

	ormDb := m.GetConnection()

	var users []*User

	query = strings.TrimSpace(query)

	if userId, err := strconv.ParseInt(query, 10, 32); err == nil {

		ormDb.Where(`agency_id = ? and id = ?`,
			agencyId, userId).Find(&users)
	}

	if len(users) == 0 {

		query = fmt.Sprintf("%%%s%%", query)

		ormDb.Where(`agency_id = ? and status in (?) and (lower(firstname) || ' ' || lower(lastname) ILIKE ?)`,
			agencyId, status, "%"+query+"%").Find(&users)

	}

	return users
}

func (m *UserRepository) ListByAgencyIdAndRole(agencyId int, roles []string) []*User {

	ormDb := m.GetConnection()

	var users []*User

	ormDb.Where(`agency_id = ? and role in (?)`, agencyId, roles).Find(&users)

	return users
}

func (m *UserRepository) ListByUserName(email string) []*User {

	ormDb := m.GetConnection()

	var users []*User

	ormDb.Where(`username = ?`, email).Find(&users)

	return users
}

func (m *UserRepository) ListByEmail(email string) []*User {

	ormDb := m.GetConnection()

	var users []*User

	ormDb.Where(`email = ?`, email).Find(&users)

	return users
}

func (m *UserRepository) IsRegisteredtoAgency(agencyId int, email string) (int, int, string, int) {

	ormDb := m.GetConnection()

	user := &User{}

	err := ormDb.Where(`email = ?`, email).First(user).Error
	if err != nil {
		return AGENT_NOT_AVAILABLE, 0, "", -1
	}
	if user.AgencyId != agencyId {
		agency := &Agency{}
		err := ormDb.First(agency, `id = ?`, user.AgencyId).Error
		if err != nil {
			return AGENT_NOT_AVAILABLE, 0, "", -1
		}
		return AGENT_OUTOF_AGENCY, user.Id, agency.Name, user.Status
	} else {
		if user.Status == USER_STATUS_ACTIVE {
			return AGENT_INOF_AGENCY_ACTIVATED, user.Id, "", user.Status
		} else {
			return AGENT_INOF_AGENCY_NOT_ACTIVATED, user.Id, "", user.Status
		}
	}
}

func (m *UserRepository) UpdateDup(userId int, agencyId int) error {
	var err error
	user := &User{}

	ormDb := m.GetConnection()

	err = ormDb.Exec(`
		update users 
		set 
			email = 'dup_' || email ,
			username = 'dup_' || username 
		where id = ? and agency_id = ?`, userId, agencyId).Error
	err = ormDb.Where(`id = ?`, userId).First(user).Error

	return err
}

func (m *UserRepository) UpdateEmail(userId int, agencyId int, email string) error {
	var err error
	user := &User{}

	ormDb := m.GetConnection()
	err = ormDb.Exec(`
		update users 
		set 
			email = ?, 
			username = ?
		where id = ? and agency_id = ?`, email, email, userId, agencyId).Error
	err = ormDb.Where(`id = ?`, userId).First(user).Error

	return err
}

func (m *UserRepository) UpdateAgentToActivate(agencyId, userId int, firstName string, lastName string, phone string) (bool, int) {
	var err error
	user := &User{}

	ormDb := m.GetConnection()

	err = ormDb.Exec(`update users set status = 2 where id = ? and agency_id = ?`, userId, agencyId).Error

	err = ormDb.Where(`id = ?`, userId).First(user).Error
	if user.FirstName == "Agent" && user.LastName == "XYZ" && user.Phone == "123456" {
		err = ormDb.Exec(`update users set firstname=?, lastName=?, phone=? where id = ? and agency_id = ?`, firstName, lastName, phone, userId, agencyId).Error
	}

	if err != nil {
		log.Printf("%s \n", err)
		return false, -1
	}

	return true, user.Status
}
func (m *UserRepository) UpdateInviteSentAt(user *User) *User {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update users set invite_sent = ? where id = ?`,
		user.InviteSent, user.Id)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return user
	}

	return user
}

func (m *UserRepository) UpdateActivatedAt(user *User) *User {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update users set activated = ?, status = ?, password = ? where id = ?`,
		user.ActivatedAt, user.Status, user.Password, user.Id)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return user
	}

	return user
}

func (m *UserRepository) UpdateLoyaltyTier(user *User) *User {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update users set loyalty_tier_level_id = ?, loyalty_tier_level_date = ? where id = ?`,
		user.LoyaltyTierLevelId, user.LoyaltyTierLevelDate, user.Id)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return user
	}

	return user
}

func (m *UserRepository) UpdateLoyaltyTierField(userId, loyaltyTierLevel int, loyaltyTierLevelDate time.Time) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update users set loyalty_tier_level_id = ?, loyalty_tier_level_date = ? where id = ?`,
		loyaltyTierLevel, loyaltyTierLevelDate, userId)

	return err.Error
}

func (m *UserRepository) UpdateBookingsToNextTier(userId, bookingsToNextTier int) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update users set bookings_to_next_tier = ? where id = ?`,
		bookingsToNextTier, userId)

	return err.Error
}

func (m *UserRepository) UpdateBehaviouralTierField(userId, behaviouraTierLevel int) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update users set behavioural_loyalty_tier_level_id = ? where id = ?`,
		behaviouraTierLevel, userId)

	return err.Error
}

func (m *UserRepository) UpdateLoyaltyAmounts(user *User) *User {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		update users 
		set 
			loyalty_amount_active = ?,
			loyalty_amount_bonus_active = ?,
			loyalty_amount_relocation_active = ?,
			loyalty_amount_pending = ?,
			loyalty_points_expire_in_30_days = ?
		where id = ?`,
		user.LoyaltyAmountActive,
		user.LoyaltyAmountBonusActive,
		user.LoyaltyAmountRelocationActive,
		user.LoyaltyAmountPending,
		user.LoyaltyPointsExpireIn30Days,
		user.Id)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return user
	}

	return user
}

func (m *UserRepository) UpdatePermission(user *User) *User {

	ormDb := m.GetConnection()

	m.Encode(user)

	err := ormDb.Exec(`update users set permissions = ? where id = ?`,
		user.PermissionsJson, user.Id)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
		return user
	}

	return user
}

func (m *UserRepository) GenerateInviteToken() string {

	ormDb := m.GetConnection()

	type Token struct {
		Token string `gorm:"column:token"`
	}

	var tokens []*Token

	ormDb.Raw("select md5(random()::text || clock_timestamp()::text) as token").Scan(&tokens)

	if len(tokens) > 0 {
		return tokens[0].Token
	}

	return ""
}

func (m *UserRepository) ListByInviteToken(inviteToken string) []*User {

	ormDb := m.GetConnection()

	var items []*User

	ormDb.Where(`invite_token = ?`, inviteToken).Find(&items)

	return items
}

func (m *UserRepository) UpdateUserStatus(agencyId, userId, status int) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update users set status = ? where id = ? and agency_id = ?`, status, userId, agencyId)

	return err.Error
}

func (m *UserRepository) UpdatePassword(user *User) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update users set password = ?, last_password_change = now() where id = ? and agency_id = ?`, user.Password, user.Id, user.AgencyId)

	return err.Error
}

func (m *UserRepository) UpdatePasswordAfterMfa(userId int, agencyId int, newPassword string) error {
	newPasswordHarsh, _ := utils.BcryptPasswordHashDefault(newPassword)
	ormDb := m.GetConnection()
	sqlErr := ormDb.Exec(`update users set password = ?, last_password_change = now() where id = ? and agency_id = ?`, newPasswordHarsh, userId, agencyId)
	return sqlErr.Error
}

func (m *UserRepository) UpdateLoyaltySegmentationRowCol(userId, rowNum, colNum int) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update users set loyalty_seg_row_num = ?, loyalty_seg_col_num = ?  where id = ?`, rowNum, colNum, userId)

	return err.Error
}

/*
func (m *UserRepository) UpdateAgentPermission(userId int, permissions []int) *User {

	ormDb := m.GetConnection()

	user := m.Get(userId)

	type Permiss struct {
		P []int `json:"p"`
	}
	permiss := Permiss{}

	json.Unmarshal([]byte(user.Permissions), &permiss)

	permiss.P = permissions

	newPermission, err := json.Marshal(permiss)
	err = ormDb.Model(&User{}).Where("id = ?", userId).Update("permissions", newPermission).Error

	if err != nil {
		return nil
	}
	updatedUser := m.Get(userId)

	return updatedUser
}
*/
