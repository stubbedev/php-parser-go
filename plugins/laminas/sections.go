package laminas

type section uint8

const (
	services section = iota
	controllers
	controllerPlugins
	viewHelpers
	formElements
	filters
	validators
	inputFilters
	hydrators
	routes
	numSections
)

type sectionSpec struct {
	key     string
	method  string
	manager string
}

const (
	keyServices          = "service_manager"
	keyDependencies      = "dependencies"
	keyControllers       = "controllers"
	keyControllerPlugins = "controller_plugins"
	keyViewHelpers       = "view_helpers"
	keyFormElements      = "form_elements"
	keyFilters           = "filters"
	keyValidators        = "validators"
	keyInputFilters      = "input_filters"
	keyHydrators         = "hydrators"
	keyRoutes            = "route_manager"
	keyAliases           = "aliases"
	keyFactories         = "factories"
	keyInvokables        = "invokables"
	getServiceConfig     = "getServiceConfig"
	getControllerConfig  = "getControllerConfig"
	getPluginConfig      = "getControllerPluginConfig"
	getViewHelperConfig  = "getViewHelperConfig"
	getFormElementConfig = "getFormElementConfig"
	getFilterConfig      = "getFilterConfig"
	getValidatorConfig   = "getValidatorConfig"
	getInputFilterConfig = "getInputFilterConfig"
	getHydratorConfig    = "getHydratorConfig"
	getRouteConfig       = "getRouteConfig"
)

var sections = [numSections]sectionSpec{
	services:          {keyServices, getServiceConfig, classServiceManager},
	controllers:       {keyControllers, getControllerConfig, classControllerManager},
	controllerPlugins: {keyControllerPlugins, getPluginConfig, classControllerPlugins},
	viewHelpers:       {keyViewHelpers, getViewHelperConfig, classViewHelpers},
	formElements:      {keyFormElements, getFormElementConfig, classFormElements},
	filters:           {keyFilters, getFilterConfig, classFilters},
	validators:        {keyValidators, getValidatorConfig, classValidators},
	inputFilters:      {keyInputFilters, getInputFilterConfig, classInputFilters},
	hydrators:         {keyHydrators, getHydratorConfig, classHydrators},
	routes:            {keyRoutes, getRouteConfig, classRoutes},
}

var sectionKeys = func() map[string]section {
	keys := map[string]section{keyDependencies: services}
	for s, spec := range sections {
		keys[spec.key] = section(s)
	}
	return keys
}()

type entryKind uint8

const (
	aliases entryKind = iota
	factories
	invokables
	numEntryKinds
)

var entryKeys = map[string]entryKind{keyAliases: aliases, keyFactories: factories, keyInvokables: invokables}

type defaultsSource struct {
	class    string
	property string
	section  section
}

var mvcDefaults = [...]defaultsSource{
	{classMvcServiceConfig, propertyMvcServiceConfig, services},
	{classMvcServiceListener, propertyMvcDefaults, services},
}
