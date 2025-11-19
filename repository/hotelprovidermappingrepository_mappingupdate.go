package repository

import (
	"log"
	"roomres/utils"
)

const (
	PopulateFromClarifiSql_simple string = `
insert into hotelprovidermapping_tmp
(
	mapping_id,
	provider_id,
	provider_hotel_id,
	rr_provider_hotel_id,
	status,
	created_at,
	updated_at
)

select
	m.mapping_id,
	m.provider_id,
	m.provider_hotel_id,
	m.rr_provider_hotel_id,
	m.status,
	now(),
	now()
from
(

	select distinct
		other_rr.mapping_id,
		other_rr.provider_id,
		other_rr.provider_hotel_id,
		other_rr.rr_provider_hotel_id,
		other_rr.status
	from 
		(
			select distinct 
				hpm_other.mapping_id, 
				1 as provider_id, 
				rr."SupplierId" as provider_hotel_id, 
				rr."SupplierId" as rr_provider_hotel_id, 
				1 as status
			from clarifi_propertymapping rr
				
				join clarifi_propertymapping other on rr."ClarifiId" = other."ClarifiId" and other."ProviderId" = <<provider_id>>
				join hotelprovidermapping_tmp hpm_other on hpm_other.provider_id = <<provider_id>> and

					--  3

					/*
					substring(other."SupplierId"  from position('-' in other."SupplierId" ) + 1)
					= 	
					substring(hpm_other.rr_provider_hotel_id  from position('-' in hpm_other.rr_provider_hotel_id ) + 1)
					*/
					

					other."SupplierId" = hpm_other.rr_provider_hotel_id  -- 6, 14

			where rr."ProviderId" = 1
		) other_rr
		left outer join hotelprovidermapping_tmp hpm_rr on 
			--other_rr.provider_hotel_id = hpm_rr.provider_hotel_id 
			other_rr.mapping_id = hpm_rr.mapping_id 
			and hpm_rr.provider_id = 1
	where hpm_rr.id is null
) m
`

	PopulateFromClarifiSql_hotelbeds string = `
insert into hotelprovidermapping_tmp
(
	mapping_id,
	provider_id,
	provider_hotel_id,
	rr_provider_hotel_id,
	status,
	created_at,
	updated_at
)

select
	m.mapping_id,
	m.provider_id,
	m.provider_hotel_id,
	m.rr_provider_hotel_id,
	m.status,
	now(),
	now()
from
(

	select distinct
		other_rr.mapping_id,
		other_rr.provider_id,
		other_rr.provider_hotel_id,
		other_rr.rr_provider_hotel_id,
		other_rr.status
	from 
		(
			select distinct 
				hpm_other.mapping_id, 
				1 as provider_id, 
				rr."SupplierId" as provider_hotel_id, 
				rr."SupplierId" as rr_provider_hotel_id, 
				1 as status
			from clarifi_propertymapping rr
				
				join clarifi_propertymapping other on rr."ClarifiId" = other."ClarifiId" and other."ProviderId" = 3
				join hotelprovidermapping_tmp hpm_other on hpm_other.provider_id = 3 and

					--  3

					substring(other."SupplierId"  from position('-' in other."SupplierId" ) + 1)
					= 	
					substring(hpm_other.rr_provider_hotel_id  from position('-' in hpm_other.rr_provider_hotel_id ) + 1)
					
					

					/*other."SupplierId" = hpm_other.rr_provider_hotel_id  -- 6, 14*/

			where rr."ProviderId" = 1
		) other_rr
		left outer join hotelprovidermapping_tmp hpm_rr on 
			--other_rr.provider_hotel_id = hpm_rr.provider_hotel_id 
			other_rr.mapping_id = hpm_rr.mapping_id 
			and hpm_rr.provider_id = 1
	where hpm_rr.id is null
) m
`
)

func (m *HotelProviderMappingRepository) PopulateHotelProviderMappingTmp_Step1() {

	ormDb := m.GetConnection()

	ormDb.Exec(`
		insert into hotelprovidermapping_tmp
		(
			mapping_id,
			provider_id,
			provider_hotel_id,
			rr_provider_hotel_id,
			status,
			created_at,
			updated_at
		)
		
		select
			t_hpm.unica_id,
			p.id,
			t_hpm.provider_hotel_id,
			replace(
				replace(
					replace(
						replace(
							replace(
								p.hotel_code_template, 
								'<hotel_code>', 
								t_hpm.provider_hotel_id
								),
							'<destination_code>',
							'DDD'
							),
						'<city_code>',
						'CCC'
						),
					'<state_code>',
					'SS'
					),
				'<country_code>',
				'NN'
				),
			1,
			now(),
			now()
		from tmp_hotelprovidermapping t_hpm
			join providers p on t_hpm.provider_family = p.mapping_provider_name
	`)
}

func (m *HotelProviderMappingRepository) PopulateHotelProviderMappingTmp_Step2_1() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		insert into hotelprovidermapping_tmp
		(
			mapping_id,
			provider_id,
			provider_hotel_id,
			rr_provider_hotel_id,
			status,
			created_at,
			updated_at
		)
		
		select
			m.mapping_id,
			m.provider_id,
			m.provider_hotel_id,
			m.rr_provider_hotel_id,
			m.status,
			now(),
			now()
		from
		(
			select distinct 
				hpm_rap.mapping_id, 
				1 as provider_id, 
				apl."EANHotelID" as provider_hotel_id, 
				apl."EANHotelID" as rr_provider_hotel_id, 
				1 as status
			from activepropertylist apl
				join hotelprovidermapping_tmp hpm_rap on apl.master_provider_hotel_id = hpm_rap.rr_provider_hotel_id and hpm_rap.provider_id = 18
			where apl.master_provider_id = 18
		) m
	`)

	if err.Error != nil {
		log.Fatal(err.Error)
	}
}

func (m *HotelProviderMappingRepository) PopulateHotelProviderMappingTmp_Step2_2() {

	ormDb := m.GetConnection()

	populateFromClarifiSql_simple_6 := utils.MultiReplace(PopulateFromClarifiSql_simple, "<<provider_id>>", "6")
	populateFromClarifiSql_simple_14 := utils.MultiReplace(PopulateFromClarifiSql_simple, "<<provider_id>>", "14")

	err := ormDb.Exec(populateFromClarifiSql_simple_6)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

	err = ormDb.Exec(PopulateFromClarifiSql_hotelbeds)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

	err = ormDb.Exec(populateFromClarifiSql_simple_14)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

}

func (m *HotelProviderMappingRepository) PopulateHotelProviderMappingTmp_Step2_3() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		insert into hotelprovidermapping_tmp
		(
			mapping_id,
			provider_id,
			provider_hotel_id,
			rr_provider_hotel_id,
			status,
			created_at,
			updated_at
		)

		select
			m.mapping_id,
			m.provider_id,
			m.provider_hotel_id,
			m.rr_provider_hotel_id,
			m.status,
			m.created_at,
			m.updated_at
		from hotelprovidermapping m
        where m.provider_id in (26, 27)
	`)

	if err.Error != nil {
		log.Fatal(err.Error)
	}
}

func (m *HotelProviderMappingRepository) PopulateHotelProviderMappingTmp_Step3() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		update hotelprovidermapping_tmp
		set
			rr_provider_hotel_id = b.rr_provider_hotel_id
		from hotelprovidermapping_tmp a
			join hotelprovidermapping b on a.provider_id = b.provider_id and a.provider_hotel_id = b.provider_hotel_id
		where a.provider_id in (11,10,9) and a.id = hotelprovidermapping_tmp.id
	`)

	if err.Error != nil {
		log.Fatal(err.Error)
	}
}

func (m *HotelProviderMappingRepository) PopulateHotelProviderMappingTmp_Step4() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		update hotelprovidermapping_tmp
		set
			status = 3
		from hotelprovidermapping_tmp hpm
			join
			(
				select distinct hpm.mapping_id
				from hotelprovidermapping_tmp hpm
					join activepropertylist apl on hpm.provider_hotel_id = cast(apl."EANHotelID" as varchar(50))
				where apl."Country" = 'AU' and hpm.provider_id = 1
			) hpm_au on hpm.mapping_id = hpm_au.mapping_id
		where hotelprovidermapping_tmp.id = hpm.id and hpm.provider_id in (11, 21, 6, 27)
	`)

	if err.Error != nil {
		log.Fatal(err.Error)
	}
}

func (m *HotelProviderMappingRepository) PopulateHotelProviderMappingTmp_Step5_1() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		update hotelprovidermapping_tmp
		set
			status = 2
		from hotelprovidermapping_tmp a
			join
			(
				select mapping_id, count(*) 
				from hotelprovidermapping_tmp 
				where provider_id = 1 and status = 1
				group by mapping_id
				having count(*) > 1 
			) b on a.mapping_id = b.mapping_id
		where a.id = hotelprovidermapping_tmp.id
	`)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

}

func (m *HotelProviderMappingRepository) PopulateHotelProviderMappingTmp_Step5_2() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		update hotelprovidermapping_tmp
		set
			status = 2
		from hotelprovidermapping_tmp a
			join
			(
				select mapping_id, provider_id, count(*) 
				from hotelprovidermapping_tmp 
				where not provider_id in (1) and status = 1
				group by mapping_id, provider_id
				having count(*) > 1
			) b on a.mapping_id = b.mapping_id and a.provider_id = b.provider_id
		where a.id = hotelprovidermapping_tmp.id
	`)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

}

func (m *HotelProviderMappingRepository) PopulateHotelProviderMappingTmp_Step6() {

	// Disable Duplicate Hotel Ids with Rapid

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		update hotelprovidermapping_tmp
		set status = 2
		
		from hotelprovidermapping_tmp hpm
			join
			(
				select
					distinct a.provider_hotel_id
				from
				(
					select provider_hotel_id, count(*)
					from hotelprovidermapping_tmp
					where provider_id = 1
					group by provider_hotel_id
					having count(*) > 1
				) a
				join hotelprovidermapping_tmp b on a.provider_hotel_id = b.provider_hotel_id and b.provider_id = 1
				join hotelprovidermapping_tmp c on b.mapping_id = c.mapping_id and c.provider_id = 18
		
			) hpm1 on hpm.provider_hotel_id = hpm1.provider_hotel_id and hpm.provider_id = 1
			left outer join hotelprovidermapping_tmp hpm2 on hpm.mapping_id = hpm2.mapping_id and hpm2.provider_id = 18
		where hpm2.id is null and hotelprovidermapping_tmp.id = hpm.id
	`)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

}

func (m *HotelProviderMappingRepository) UpdateMissingBookingProviderHotelIds() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		update bookings
		set
			provider_hotel_id = hpm_provider.provider_hotel_id,
			unica_mapping_id = hpm_ean.mapping_id 
		from bookings b
			join providers p on b.provider_id = p.id
			join hotelprovidermapping hpm_ean on b.hotel_id = cast(hpm_ean.provider_hotel_id as int) and hpm_ean.provider_id = 1
			join hotelprovidermapping hpm_provider on hpm_ean.mapping_id = hpm_provider.mapping_id and hpm_provider.provider_id = b.provider_id
		where b.provider_hotel_id is null and bookings.id = b.id
	`)

	if err.Error != nil {
		log.Fatal(err.Error)
	}

}
