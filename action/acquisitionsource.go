package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	// "github.com/dustin/go-humanize"
)

type AcquisitionSourceAction struct {
	Context                     *rrcontext.Context
	AcquisitionSourceRepository repository.IAcquisitionSourceRepository
}

func NewAcquisitionSourceAction(context *rrcontext.Context) *AcquisitionSourceAction {

	return &AcquisitionSourceAction{
		Context:                     context,
		AcquisitionSourceRepository: context.RepositoryFactory.CreateAcquisitionSourceRepository(),
	}
}

func (m *AcquisitionSourceAction) List() []*model.AcquisitionSource {

	response := []*model.AcquisitionSource{}

	acquisitionsources := m.AcquisitionSourceRepository.List()

	for _, acquisitionsource := range acquisitionsources {
		response = append(response, &model.AcquisitionSource{
			Id:          acquisitionsource.Id,
			Name:        acquisitionsource.Name,
			DisplayName: acquisitionsource.DisplayName,
			Territory:   acquisitionsource.Territory,
		})
	}

	return response
}
