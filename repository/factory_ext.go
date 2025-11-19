package repository

func (m *RepositoryFactory) CreateUserTierChangeRepository() IUserTierChangeRepository {

	repository := NewUserTierChangeRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserTierChangeRepository(repository)
}

func (m *RepositoryFactory) CreateDeferRuleRepository() IDeferRuleRepository {

	repository := NewDeferRuleRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IDeferRuleRepository(repository)
}

func (m *RepositoryFactory) CreateLoyaltyTierPromoRepository() ILoyaltyTierPromoRepository {

	repository := NewLoyaltyTierPromoRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return ILoyaltyTierPromoRepository(repository)
}

func (m *RepositoryFactory) CreateUserLoyaltyTierUpdateRepository() IUserLoyaltyTierUpdateRepository {

	repository := NewUserLoyaltyTierUpdateRepository(m.ConnectionSettings)
	repository.RepositoryFactory = m

	return IUserLoyaltyTierUpdateRepository(repository)
}
