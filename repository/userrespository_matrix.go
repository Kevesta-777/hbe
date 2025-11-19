package repository

import (
	"bytes"
	"fmt"
)

var SQL_SILVER_SMALL_SEARCHES string = `
select count(distinct u.id) as num_agents
from users u
	join agencies a on u.agency_id = a.id
	left outer join users_stats us on u.id = us.user_id
where (us.user_id is null or us.last30days_searches = 0) and u.total_number_of_bookings = 0
`

var SQL_SILVER_MEDIUM_SEARCHES string = `
select count(distinct u.id) as num_agents
from users u
	join agencies a on u.agency_id = a.id
	join users_stats us on u.id = us.user_id
where us.last30days_searches between 1 and 10 and u.total_number_of_bookings = 0
`

var SQL_SILVER_LARGE_SEARCHES string = `
select count(distinct u.id) as num_agents
from users u
	join agencies a on u.agency_id = a.id
	join users_stats us on u.id = us.user_id
where us.last30days_searches >= 11 and u.total_number_of_bookings = 0
`

var SQL_GOLD_SMALL_SEARCHES string = `
select count(distinct u.id) as num_agents
from users u
	join agencies a on u.agency_id = a.id
	left outer join users_stats us on u.id = us.user_id
where u.loyalty_tier_level_id = 1 and (us.user_id is null or us.last30days_searches = 0) and u.total_number_of_bookings > 0
`

var SQL_GOLD_MEDIUM_SEARCHES string = `
select count(distinct u.id) as num_agents
from users u
	join agencies a on u.agency_id = a.id
	join users_stats us on u.id = us.user_id
where u.loyalty_tier_level_id = 1 and us.last30days_searches between 1 and 10  and u.total_number_of_bookings > 0
`

var SQL_GOLD_LARGE_SEARCHES string = `
select count(distinct u.id) as num_agents
from users u
	join agencies a on u.agency_id = a.id
	join users_stats us on u.id = us.user_id
where u.loyalty_tier_level_id = 1 and us.last30days_searches >= 11  and u.total_number_of_bookings > 0
`

var SQL_PLATINUM_SMALL_SEARCHES string = `
select count(distinct u.id) as num_agents
from users u
	join agencies a on u.agency_id = a.id
	left outer join users_stats us on u.id = us.user_id
where u.loyalty_tier_level_id in (2, 3) and (us.user_id is null or us.last30days_searches = 0)
`

var SQL_PLATINUM_MEDIUM_SEARCHES string = `
select count(distinct u.id) as num_agents
from users u
	join agencies a on u.agency_id = a.id
	join users_stats us on u.id = us.user_id
where u.loyalty_tier_level_id in (2, 3) and us.last30days_searches between 1 and 10
`

var SQL_PLATINUM_LARGE_SEARCHES string = `
select count(distinct u.id) as num_agents
from users u
	join agencies a on u.agency_id = a.id
	join users_stats us on u.id = us.user_id
where u.loyalty_tier_level_id in (2, 3) and us.last30days_searches >= 11
`

func (m *UserRepository) GetSilverSmallSearches(profileId, status int) int {
	count := 0
	db := m.GetConnection()

	var countText string
	query := &bytes.Buffer{}
	var args []interface{}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("a.profile_id = ?")
		args = append(args, profileId)
	}

	if status > 0 {
		query.WriteString(" and ")
		query.WriteString("u.status = ?")
		args = append(args, status)
	}

	countText = fmt.Sprintf("%s %s", SQL_SILVER_SMALL_SEARCHES, query.String())

	db.Raw(countText, args...).Count(&count)

	return count
}

func (m *UserRepository) GetSilverMediumSearches(profileId, status int) int {
	count := 0
	db := m.GetConnection()

	var countText string
	query := &bytes.Buffer{}
	var args []interface{}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("a.profile_id = ?")
		args = append(args, profileId)
	}

	if status > 0 {
		query.WriteString(" and ")
		query.WriteString("u.status = ?")
		args = append(args, status)
	}

	countText = fmt.Sprintf("%s %s", SQL_SILVER_MEDIUM_SEARCHES, query.String())

	db.Raw(countText, args...).Count(&count)

	return count
}

func (m *UserRepository) GetSilverLargeSearches(profileId, status int) int {
	count := 0
	db := m.GetConnection()

	var countText string
	query := &bytes.Buffer{}
	var args []interface{}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("a.profile_id = ?")
		args = append(args, profileId)
	}

	if status > 0 {
		query.WriteString(" and ")
		query.WriteString("u.status = ?")
		args = append(args, status)
	}

	countText = fmt.Sprintf("%s %s", SQL_SILVER_LARGE_SEARCHES, query.String())

	db.Raw(countText, args...).Count(&count)

	return count
}

func (m *UserRepository) GetGoldSmallSearches(profileId, status int) int {
	count := 0
	db := m.GetConnection()

	var countText string
	query := &bytes.Buffer{}
	var args []interface{}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("a.profile_id = ?")
		args = append(args, profileId)
	}

	if status > 0 {
		query.WriteString(" and ")
		query.WriteString("u.status = ?")
		args = append(args, status)
	}

	countText = fmt.Sprintf("%s %s", SQL_GOLD_SMALL_SEARCHES, query.String())

	db.Raw(countText, args...).Count(&count)

	return count
}

func (m *UserRepository) GetGoldMediumSearches(profileId, status int) int {
	count := 0
	db := m.GetConnection()

	var countText string
	query := &bytes.Buffer{}
	var args []interface{}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("a.profile_id = ?")
		args = append(args, profileId)
	}

	if status > 0 {
		query.WriteString(" and ")
		query.WriteString("u.status = ?")
		args = append(args, status)
	}

	countText = fmt.Sprintf("%s %s", SQL_GOLD_MEDIUM_SEARCHES, query.String())

	db.Raw(countText, args...).Count(&count)

	return count
}

func (m *UserRepository) GetGoldLargeSearches(profileId, status int) int {
	count := 0
	db := m.GetConnection()

	var countText string
	query := &bytes.Buffer{}
	var args []interface{}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("a.profile_id = ?")
		args = append(args, profileId)
	}

	if status > 0 {
		query.WriteString(" and ")
		query.WriteString("u.status = ?")
		args = append(args, status)
	}

	countText = fmt.Sprintf("%s %s", SQL_GOLD_LARGE_SEARCHES, query.String())

	db.Raw(countText, args...).Count(&count)

	return count
}

func (m *UserRepository) GetPlatinumSmallSearches(profileId, status int) int {
	count := 0
	db := m.GetConnection()

	var countText string
	query := &bytes.Buffer{}
	var args []interface{}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("a.profile_id = ?")
		args = append(args, profileId)
	}

	if status > 0 {
		query.WriteString(" and ")
		query.WriteString("u.status = ?")
		args = append(args, status)
	}

	countText = fmt.Sprintf("%s %s", SQL_PLATINUM_SMALL_SEARCHES, query.String())

	db.Raw(countText, args...).Count(&count)

	return count
}

func (m *UserRepository) GetPlatinumMediumSearches(profileId, status int) int {
	count := 0
	db := m.GetConnection()

	var countText string
	query := &bytes.Buffer{}
	var args []interface{}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("a.profile_id = ?")
		args = append(args, profileId)
	}

	if status > 0 {
		query.WriteString(" and ")
		query.WriteString("u.status = ?")
		args = append(args, status)
	}

	countText = fmt.Sprintf("%s %s", SQL_PLATINUM_MEDIUM_SEARCHES, query.String())

	db.Raw(countText, args...).Count(&count)

	return count
}

func (m *UserRepository) GetPlatinumLargeSearches(profileId, status int) int {
	count := 0
	db := m.GetConnection()

	var countText string
	query := &bytes.Buffer{}
	var args []interface{}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("a.profile_id = ?")
		args = append(args, profileId)
	}

	if status > 0 {
		query.WriteString(" and ")
		query.WriteString("u.status = ?")
		args = append(args, status)
	}

	countText = fmt.Sprintf("%s %s", SQL_PLATINUM_LARGE_SEARCHES, query.String())

	db.Raw(countText, args...).Count(&count)

	return count
}
