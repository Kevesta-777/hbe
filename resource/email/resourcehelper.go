package resource

var ResourceHelperGlobal *ResourceHelper = &ResourceHelper{}

type ResourceHelper struct {
}

func (m *ResourceHelper) LoadString(resourceName string) string {

	if resourceString, ok := ContentItems[resourceName]; ok {
		return resourceString
	}

	return ""
}
