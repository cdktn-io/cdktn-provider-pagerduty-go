// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datapagerdutyautomationactionsaction

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-pagerduty-go/pagerduty/v18/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-pagerduty-go/pagerduty/v18/datapagerdutyautomationactionsaction/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/pagerduty/pagerduty/3.38.0/docs/data-sources/automation_actions_action pagerduty_automation_actions_action}.
type DataPagerdutyAutomationActionsAction interface {
	cdktn.TerraformDataSource
	ActionClassification() *string
	SetActionClassification(val *string)
	ActionClassificationInput() *string
	ActionDataReference() DataPagerdutyAutomationActionsActionActionDataReferenceList
	ActionType() *string
	AllowInvocationFromEventOrchestration() interface{}
	SetAllowInvocationFromEventOrchestration(val interface{})
	AllowInvocationFromEventOrchestrationInput() interface{}
	AllowInvocationManually() interface{}
	SetAllowInvocationManually(val interface{})
	AllowInvocationManuallyInput() interface{}
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	CreationTime() *string
	SetCreationTime(val *string)
	CreationTimeInput() *string
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	Description() *string
	SetDescription(val *string)
	DescriptionInput() *string
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	Id() *string
	SetId(val *string)
	IdInput() *string
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	MapToAllServices() interface{}
	SetMapToAllServices(val interface{})
	MapToAllServicesInput() interface{}
	ModifyTime() *string
	SetModifyTime(val *string)
	ModifyTimeInput() *string
	Name() *string
	// The tree node.
	Node() constructs.Node
	OnlyInvocableOnUnresolvedIncidents() interface{}
	SetOnlyInvocableOnUnresolvedIncidents(val interface{})
	OnlyInvocableOnUnresolvedIncidentsInput() interface{}
	// Experimental.
	Provider() cdktn.TerraformProvider
	// Experimental.
	SetProvider(val cdktn.TerraformProvider)
	// Experimental.
	RawOverrides() interface{}
	RunnerId() *string
	SetRunnerId(val *string)
	RunnerIdInput() *string
	RunnerType() *string
	SetRunnerType(val *string)
	RunnerTypeInput() *string
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Type() *string
	SetType(val *string)
	TypeInput() *string
	// Adds a dependency on another element, rendered in `depends_on` after the existing entries of `dependsOn`.
	// Experimental.
	AddDependsOn(dependency cdktn.ITerraformDependable)
	// Experimental.
	AddOverride(path *string, value interface{})
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Address of one instance of this data source when it was created with `forEach` or `count`, usable wherever an `fqn` is, e.g. to reach an attribute of that instance with `Fn.lookupNested(res.instanceFqn("key"), ["attr"])`, which renders `data.type.id["key"].attr`. `Fn.lookupNested(res.fqn, ["key", "attr"])` would render `data.type.id.key.attr`, which Terraform rejects for `for_each`.
	// Experimental.
	InstanceFqn(key interface{}) *string
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	// Overrides the auto-generated logical ID with a specific ID.
	// Experimental.
	OverrideLogicalId(newLogicalId *string)
	// Registers a synth-time validation that the project's declared targetVersions admit the given provider-protocol feature family.
	//
	// Called by generated provider bindings when a versioned feature is
	// structurally in use - the element's existence in the construct tree
	// already implies the feature is used, e.g. constructing a
	// `TerraformEphemeralResource` at all - so, unlike
	// `_registerResolveDiscoveredProviderFeatureUsage`, this registration is
	// never deactivated by `_resetResolveDiscoveredProviderFeatureUsage`. Not
	// intended to be called directly by user code. Lives on `TerraformElement`
	// (rather than `TerraformResource`) so it covers any element subclass
	// that needs it.
	// Experimental.
	RegisterProviderFeatureUsage(feature cdktn.ProviderFeature)
	ResetActionClassification()
	ResetAllowInvocationFromEventOrchestration()
	ResetAllowInvocationManually()
	ResetCreationTime()
	ResetDescription()
	ResetMapToAllServices()
	ResetModifyTime()
	ResetOnlyInvocableOnUnresolvedIncidents()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetRunnerId()
	ResetRunnerType()
	ResetType()
	SynthesizeAttributes() *map[string]interface{}
	SynthesizeHclAttributes() *map[string]interface{}
	// Adds this resource to the terraform JSON output.
	// Experimental.
	ToHclTerraform() interface{}
	// Experimental.
	ToMetadata() interface{}
	// Returns a string representation of this construct.
	ToString() *string
	// Adds this resource to the terraform JSON output.
	// Experimental.
	ToTerraform() interface{}
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for DataPagerdutyAutomationActionsAction
type jsiiProxy_DataPagerdutyAutomationActionsAction struct {
	internal.Type__cdktnTerraformDataSource
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) ActionClassification() *string {
	var returns *string
	_jsii_.Get(
		j,
		"actionClassification",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) ActionClassificationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"actionClassificationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) ActionDataReference() DataPagerdutyAutomationActionsActionActionDataReferenceList {
	var returns DataPagerdutyAutomationActionsActionActionDataReferenceList
	_jsii_.Get(
		j,
		"actionDataReference",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) ActionType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"actionType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) AllowInvocationFromEventOrchestration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allowInvocationFromEventOrchestration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) AllowInvocationFromEventOrchestrationInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allowInvocationFromEventOrchestrationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) AllowInvocationManually() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allowInvocationManually",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) AllowInvocationManuallyInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allowInvocationManuallyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) CreationTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"creationTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) CreationTimeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"creationTimeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) DescriptionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"descriptionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) MapToAllServices() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"mapToAllServices",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) MapToAllServicesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"mapToAllServicesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) ModifyTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modifyTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) ModifyTimeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modifyTimeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) OnlyInvocableOnUnresolvedIncidents() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"onlyInvocableOnUnresolvedIncidents",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) OnlyInvocableOnUnresolvedIncidentsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"onlyInvocableOnUnresolvedIncidentsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) RunnerId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runnerId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) RunnerIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runnerIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) RunnerType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runnerType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) RunnerTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runnerTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) Type() *string {
	var returns *string
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction) TypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"typeInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/pagerduty/pagerduty/3.38.0/docs/data-sources/automation_actions_action pagerduty_automation_actions_action} Data Source.
func NewDataPagerdutyAutomationActionsAction(scope constructs.Construct, id *string, config *DataPagerdutyAutomationActionsActionConfig) DataPagerdutyAutomationActionsAction {
	_init_.Initialize()

	if err := validateNewDataPagerdutyAutomationActionsActionParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataPagerdutyAutomationActionsAction{}

	_jsii_.Create(
		"@cdktn/provider-pagerduty.dataPagerdutyAutomationActionsAction.DataPagerdutyAutomationActionsAction",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/pagerduty/pagerduty/3.38.0/docs/data-sources/automation_actions_action pagerduty_automation_actions_action} Data Source.
func NewDataPagerdutyAutomationActionsAction_Override(d DataPagerdutyAutomationActionsAction, scope constructs.Construct, id *string, config *DataPagerdutyAutomationActionsActionConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-pagerduty.dataPagerdutyAutomationActionsAction.DataPagerdutyAutomationActionsAction",
		[]interface{}{scope, id, config},
		d,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetActionClassification(val *string) {
	if err := j.validateSetActionClassificationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"actionClassification",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetAllowInvocationFromEventOrchestration(val interface{}) {
	if err := j.validateSetAllowInvocationFromEventOrchestrationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"allowInvocationFromEventOrchestration",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetAllowInvocationManually(val interface{}) {
	if err := j.validateSetAllowInvocationManuallyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"allowInvocationManually",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetCreationTime(val *string) {
	if err := j.validateSetCreationTimeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"creationTime",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetDescription(val *string) {
	if err := j.validateSetDescriptionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"description",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetMapToAllServices(val interface{}) {
	if err := j.validateSetMapToAllServicesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"mapToAllServices",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetModifyTime(val *string) {
	if err := j.validateSetModifyTimeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"modifyTime",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetOnlyInvocableOnUnresolvedIncidents(val interface{}) {
	if err := j.validateSetOnlyInvocableOnUnresolvedIncidentsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"onlyInvocableOnUnresolvedIncidents",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetRunnerId(val *string) {
	if err := j.validateSetRunnerIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"runnerId",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetRunnerType(val *string) {
	if err := j.validateSetRunnerTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"runnerType",
		val,
	)
}

func (j *jsiiProxy_DataPagerdutyAutomationActionsAction)SetType(val *string) {
	if err := j.validateSetTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"type",
		val,
	)
}

// Generates CDKTN code for importing a DataPagerdutyAutomationActionsAction resource upon running "cdktn plan <stack-name>".
func DataPagerdutyAutomationActionsAction_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateDataPagerdutyAutomationActionsAction_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-pagerduty.dataPagerdutyAutomationActionsAction.DataPagerdutyAutomationActionsAction",
		"generateConfigForImport",
		[]interface{}{scope, importToId, importFromId, provider},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func DataPagerdutyAutomationActionsAction_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDataPagerdutyAutomationActionsAction_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-pagerduty.dataPagerdutyAutomationActionsAction.DataPagerdutyAutomationActionsAction",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func DataPagerdutyAutomationActionsAction_IsTerraformDataSource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDataPagerdutyAutomationActionsAction_IsTerraformDataSourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-pagerduty.dataPagerdutyAutomationActionsAction.DataPagerdutyAutomationActionsAction",
		"isTerraformDataSource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func DataPagerdutyAutomationActionsAction_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDataPagerdutyAutomationActionsAction_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-pagerduty.dataPagerdutyAutomationActionsAction.DataPagerdutyAutomationActionsAction",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func DataPagerdutyAutomationActionsAction_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-pagerduty.dataPagerdutyAutomationActionsAction.DataPagerdutyAutomationActionsAction",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := d.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) AddOverride(path *string, value interface{}) {
	if err := d.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := d.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := d.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		d,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := d.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		d,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := d.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		d,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := d.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		d,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := d.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		d,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) GetStringAttribute(terraformAttribute *string) *string {
	if err := d.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := d.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		d,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) InstanceFqn(key interface{}) *string {
	if err := d.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) OverrideLogicalId(newLogicalId *string) {
	if err := d.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := d.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetActionClassification() {
	_jsii_.InvokeVoid(
		d,
		"resetActionClassification",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetAllowInvocationFromEventOrchestration() {
	_jsii_.InvokeVoid(
		d,
		"resetAllowInvocationFromEventOrchestration",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetAllowInvocationManually() {
	_jsii_.InvokeVoid(
		d,
		"resetAllowInvocationManually",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetCreationTime() {
	_jsii_.InvokeVoid(
		d,
		"resetCreationTime",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetDescription() {
	_jsii_.InvokeVoid(
		d,
		"resetDescription",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetMapToAllServices() {
	_jsii_.InvokeVoid(
		d,
		"resetMapToAllServices",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetModifyTime() {
	_jsii_.InvokeVoid(
		d,
		"resetModifyTime",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetOnlyInvocableOnUnresolvedIncidents() {
	_jsii_.InvokeVoid(
		d,
		"resetOnlyInvocableOnUnresolvedIncidents",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		d,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetRunnerId() {
	_jsii_.InvokeVoid(
		d,
		"resetRunnerId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetRunnerType() {
	_jsii_.InvokeVoid(
		d,
		"resetRunnerType",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ResetType() {
	_jsii_.InvokeVoid(
		d,
		"resetType",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataPagerdutyAutomationActionsAction) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		d,
		"with",
		args,
		&returns,
	)

	return returns
}

