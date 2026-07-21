package transformer

import (
	"fmt"
	"strings"

	"github.com/antlr4-go/antlr/v4"
	fgav1 "github.com/revotech-group/fga-api/proto/fga/v1"
	"google.golang.org/protobuf/encoding/protojson"

	parser "github.com/revotech-group/fga-language/pkg/go/gen"
)

type RelationDefinitionOperator string

const (
	RELATION_DEFINITION_OPERATOR_NONE    RelationDefinitionOperator = ""        //nolint:stylecheck,revive
	RELATION_DEFINITION_OPERATOR_OR      RelationDefinitionOperator = "or"      //nolint:stylecheck,revive
	RELATION_DEFINITION_OPERATOR_AND     RelationDefinitionOperator = "and"     //nolint:stylecheck,revive
	RELATION_DEFINITION_OPERATOR_BUT_NOT RelationDefinitionOperator = "but not" //nolint:stylecheck,revive
)

// OpenFGA DSL Listener

type relation struct {
	Name     string
	Rewrites []*fgav1.Userset
	Operator RelationDefinitionOperator
	TypeInfo fgav1.RelationTypeInfo
}

type stackRelation struct {
	Rewrites []*fgav1.Userset
	Operator RelationDefinitionOperator
}

type OpenFgaDslListener struct {
	*parser.BaseOpenFGAParserListener

	authorizationModel fgav1.AuthorizationModel
	currentTypeDef     *fgav1.TypeDefinition
	currentRelation    *relation
	currentCondition   *fgav1.Condition
	rewriteStack       []*stackRelation
	isModularModel     bool
	moduleName         string
	typeDefExtensions  map[string]*fgav1.TypeDefinition
}

func newOpenFgaDslListener() *OpenFgaDslListener {
	return new(OpenFgaDslListener)
}

func ParseExpression(rewrites []*fgav1.Userset, operator RelationDefinitionOperator) *fgav1.Userset {
	var relationDef *fgav1.Userset

	if len(rewrites) == 0 {
		return nil
	}

	if len(rewrites) == 1 {
		relationDef = rewrites[0]
	} else {
		switch operator {
		case RELATION_DEFINITION_OPERATOR_NONE:
			// do nothing
		case RELATION_DEFINITION_OPERATOR_OR:
			relationDef = &fgav1.Userset{
				Userset: &fgav1.Userset_Union{
					Union: &fgav1.Usersets{
						Child: rewrites,
					},
				},
			}
		case RELATION_DEFINITION_OPERATOR_AND:
			relationDef = &fgav1.Userset{
				Userset: &fgav1.Userset_Intersection{
					Intersection: &fgav1.Usersets{
						Child: rewrites,
					},
				},
			}
		case RELATION_DEFINITION_OPERATOR_BUT_NOT:
			relationDef = &fgav1.Userset{
				Userset: &fgav1.Userset_Difference{
					Difference: &fgav1.Difference{
						Base:     rewrites[0],
						Subtract: rewrites[1],
					},
				},
			}
		}
	}

	return relationDef
}

func (l *OpenFgaDslListener) EnterMain(_ *parser.MainContext) {
	l.authorizationModel.Conditions = map[string]*fgav1.Condition{}
}

func (l *OpenFgaDslListener) ExitModuleHeader(ctx *parser.ModuleHeaderContext) {
	l.isModularModel = true
	if ctx.GetModuleName() != nil {
		l.moduleName = ctx.GetModuleName().GetText()
		l.typeDefExtensions = map[string]*fgav1.TypeDefinition{}
	}
}

func (l *OpenFgaDslListener) ExitModelHeader(ctx *parser.ModelHeaderContext) {
	if ctx.GetSchemaVersion() != nil {
		l.authorizationModel.SchemaVersion = ctx.GetSchemaVersion().GetText()
	}
}

func (l *OpenFgaDslListener) EnterTypeDef(ctx *parser.TypeDefContext) {
	if ctx.GetTypeName() == nil {
		return
	}

	if ctx.EXTEND() != nil && !l.isModularModel {
		ctx.GetParser().NotifyErrorListeners(
			"extend can only be used in a modular model",
			ctx.GetTypeName().GetStart(),
			nil,
		)
	}

	l.currentTypeDef = &fgav1.TypeDefinition{
		Type:      ctx.GetTypeName().GetText(),
		Relations: map[string]*fgav1.Userset{},
		Metadata: &fgav1.Metadata{
			Relations: map[string]*fgav1.RelationMetadata{},
		},
	}

	if l.isModularModel {
		l.currentTypeDef.Metadata.Module = l.moduleName
	}
}

func (l *OpenFgaDslListener) EnterConditions(_ *parser.ConditionsContext) {
	l.authorizationModel.Conditions = map[string]*fgav1.Condition{}
}

func (l *OpenFgaDslListener) EnterCondition(ctx *parser.ConditionContext) {
	if ctx.ConditionName() == nil {
		return
	}

	conditionName := ctx.ConditionName().GetText()
	if l.authorizationModel.GetConditions()[conditionName] != nil {
		ctx.GetParser().NotifyErrorListeners(
			fmt.Sprintf("condition '%s' is already defined in the model", conditionName),
			ctx.ConditionName().GetStart(),
			nil)
	}

	l.currentCondition = &fgav1.Condition{
		Name:       conditionName,
		Expression: "",
		Parameters: map[string]*fgav1.ConditionParamTypeRef{},
	}

	if l.isModularModel {
		l.currentCondition.Metadata = &fgav1.ConditionMetadata{
			Module: l.moduleName,
		}
	}
}

func (l *OpenFgaDslListener) ExitConditionParameter(ctx *parser.ConditionParameterContext) {
	if ctx.ParameterName() == nil || ctx.ParameterType() == nil {
		return
	}

	parameterName := ctx.ParameterName().GetText()
	if l.currentCondition.GetParameters()[parameterName] != nil {
		ctx.GetParser().NotifyErrorListeners(
			fmt.Sprintf("parameter '%s' is already defined in the condition '%s'", parameterName, l.currentCondition.GetName()),
			ctx.ParameterName().GetStart(),
			nil)
	}

	paramContainer := ctx.ParameterType().CONDITION_PARAM_CONTAINER()
	typeNameString := ctx.ParameterType().GetText()

	var genericName *fgav1.ConditionParamTypeRef_TypeName

	if paramContainer != nil {
		typeNameString = paramContainer.GetText()
		genericType := ctx.ParameterType().CONDITION_PARAM_TYPE()

		if genericType != nil {
			genericString := ctx.ParameterType().CONDITION_PARAM_TYPE().GetText()
			genericName = new(fgav1.ConditionParamTypeRef_TypeName)
			*genericName = fgav1.ConditionParamTypeRef_TypeName(
				fgav1.ConditionParamTypeRef_TypeName_value["TYPE_NAME_"+strings.ToUpper(genericString)],
			)
		}
	}

	typeName := new(fgav1.ConditionParamTypeRef_TypeName)
	*typeName = fgav1.ConditionParamTypeRef_TypeName(
		fgav1.ConditionParamTypeRef_TypeName_value["TYPE_NAME_"+strings.ToUpper(typeNameString)],
	)
	conditionParamTypeRef := &fgav1.ConditionParamTypeRef{
		TypeName:     *typeName,
		GenericTypes: []*fgav1.ConditionParamTypeRef{},
	}

	if genericName != nil {
		conditionParamTypeRef.GenericTypes = append(conditionParamTypeRef.GenericTypes, &fgav1.ConditionParamTypeRef{
			TypeName: *genericName,
		})
	}

	l.currentCondition.Parameters[parameterName] = conditionParamTypeRef
}

func (l *OpenFgaDslListener) ExitConditionExpression(ctx *parser.ConditionExpressionContext) {
	l.currentCondition.Expression = strings.TrimRight(ctx.GetText(), "\n")
}

func (l *OpenFgaDslListener) ExitCondition(_ *parser.ConditionContext) {
	if l.currentCondition != nil {
		l.authorizationModel.Conditions[l.currentCondition.GetName()] = l.currentCondition

		l.currentCondition = nil
	}
}

func (l *OpenFgaDslListener) ExitTypeDef(ctx *parser.TypeDefContext) {
	if l.currentTypeDef == nil || l.currentTypeDef.GetType() == "" {
		return
	}

	if !l.isModularModel && len(l.currentTypeDef.GetMetadata().GetRelations()) == 0 {
		l.currentTypeDef.Metadata = nil
	} else if l.isModularModel && len(l.currentTypeDef.GetMetadata().GetRelations()) == 0 {
		l.currentTypeDef.Metadata.Relations = nil
	}

	l.authorizationModel.TypeDefinitions = append(l.authorizationModel.TypeDefinitions, l.currentTypeDef)

	if ctx.EXTEND() != nil && l.isModularModel {
		if typeDefExists := l.typeDefExtensions[l.currentTypeDef.GetType()]; typeDefExists != nil {
			ctx.GetParser().NotifyErrorListeners(
				fmt.Sprintf("'%s' is already extended in file.", l.currentTypeDef.GetType()),
				ctx.GetTypeName().GetStart(),
				nil,
			)
		} else {
			l.typeDefExtensions[l.currentTypeDef.GetType()] = l.currentTypeDef
		}
	}

	l.currentTypeDef = nil
}

func (l *OpenFgaDslListener) EnterRelationDeclaration(_ *parser.RelationDeclarationContext) {
	l.currentRelation = &relation{
		Rewrites: []*fgav1.Userset{},
		TypeInfo: fgav1.RelationTypeInfo{DirectlyRelatedUserTypes: []*fgav1.RelationReference{}},
	}

	l.rewriteStack = []*stackRelation{}
}

func (l *OpenFgaDslListener) ExitRelationDeclaration(ctx *parser.RelationDeclarationContext) {
	if ctx.RelationName() == nil {
		return
	}

	relationName := ctx.RelationName().GetText()
	relationDef := ParseExpression(l.currentRelation.Rewrites, l.currentRelation.Operator)

	if relationDef != nil {
		if l.currentTypeDef.GetRelations()[relationName] != nil {
			ctx.GetParser().NotifyErrorListeners(
				fmt.Sprintf("'%s' is already defined in '%s'", relationName, l.currentTypeDef.GetType()),
				ctx.RelationName().GetStart(),
				nil)
		}

		l.currentTypeDef.Relations[relationName] = relationDef
		directlyRelatedUserTypes := l.currentRelation.TypeInfo.GetDirectlyRelatedUserTypes()
		l.currentTypeDef.Metadata.Relations[relationName] = &fgav1.RelationMetadata{
			DirectlyRelatedUserTypes: directlyRelatedUserTypes,
		}

		isExtension := false
		if parent, ok := ctx.GetParent().(*parser.TypeDefContext); ok {
			isExtension = parent.EXTEND() != nil
		}

		if l.isModularModel && isExtension {
			l.currentTypeDef.Metadata.Relations[relationName].Module = l.moduleName
		}
	}

	l.currentRelation = nil
}

func (l *OpenFgaDslListener) EnterRelationDefDirectAssignment(_ *parser.RelationDefDirectAssignmentContext) {
	l.currentRelation.TypeInfo = fgav1.RelationTypeInfo{DirectlyRelatedUserTypes: []*fgav1.RelationReference{}}
}

func (l *OpenFgaDslListener) ExitRelationDefDirectAssignment(_ *parser.RelationDefDirectAssignmentContext) {
	partialRewrite := &fgav1.Userset{Userset: &fgav1.Userset_This{}}

	l.currentRelation.Rewrites = append(l.currentRelation.Rewrites, partialRewrite)
}

func (l *OpenFgaDslListener) ExitRelationDefTypeRestriction(ctx *parser.RelationDefTypeRestrictionContext) {
	baseRestriction := ctx.RelationDefTypeRestrictionBase()
	if baseRestriction == nil {
		return
	}

	_type := baseRestriction.GetRelationDefTypeRestrictionType()
	usersetRestriction := baseRestriction.GetRelationDefTypeRestrictionRelation()
	wildcardRestriction := baseRestriction.GetRelationDefTypeRestrictionWildcard()
	conditionName := ctx.ConditionName()

	relationRef := &fgav1.RelationReference{}
	if _type != nil {
		relationRef.Type = _type.GetText()
	}

	if conditionName != nil {
		relationRef.Condition = conditionName.GetText()
	}

	if usersetRestriction != nil {
		relationRef.RelationOrWildcard = &fgav1.RelationReference_Relation{
			Relation: usersetRestriction.GetText(),
		}
	}

	if wildcardRestriction != nil {
		relationRef.RelationOrWildcard = &fgav1.RelationReference_Wildcard{Wildcard: &fgav1.Wildcard{}}
	}

	l.currentRelation.TypeInfo.DirectlyRelatedUserTypes = append(
		l.currentRelation.TypeInfo.DirectlyRelatedUserTypes, relationRef,
	)
}

func (l *OpenFgaDslListener) ExitRelationDefRewrite(ctx *parser.RelationDefRewriteContext) {
	var partialRewrite *fgav1.Userset

	computedUserset := &fgav1.ObjectRelation{
		Relation: ctx.GetRewriteComputedusersetName().GetText(),
	}

	if ctx.GetRewriteTuplesetName() == nil {
		partialRewrite = &fgav1.Userset{Userset: &fgav1.Userset_ComputedUserset{
			ComputedUserset: computedUserset,
		}}
	} else {
		partialRewrite = &fgav1.Userset{Userset: &fgav1.Userset_TupleToUserset{
			TupleToUserset: &fgav1.TupleToUserset{
				ComputedUserset: computedUserset,
				Tupleset: &fgav1.ObjectRelation{
					Relation: ctx.GetRewriteTuplesetName().GetText(),
				},
			},
		}}
	}

	l.currentRelation.Rewrites = append(l.currentRelation.Rewrites, partialRewrite)
}

func (l *OpenFgaDslListener) ExitRelationRecurse(_ *parser.RelationRecurseContext) {
	if l.currentRelation == nil {
		return
	}

	relationDef := ParseExpression(l.currentRelation.Rewrites, l.currentRelation.Operator)

	if relationDef != nil {
		l.currentRelation.Rewrites = []*fgav1.Userset{relationDef}
	}
}

func (l *OpenFgaDslListener) EnterRelationRecurseNoDirect(_ *parser.RelationRecurseNoDirectContext) {
	if l.rewriteStack != nil {
		l.rewriteStack = append(l.rewriteStack, &stackRelation{
			Rewrites: l.currentRelation.Rewrites,
			Operator: l.currentRelation.Operator,
		})
	}

	l.currentRelation.Rewrites = []*fgav1.Userset{}
}

func (l *OpenFgaDslListener) ExitRelationRecurseNoDirect(_ *parser.RelationRecurseNoDirectContext) {
	if l.currentRelation == nil {
		return
	}

	relationDef := ParseExpression(l.currentRelation.Rewrites, l.currentRelation.Operator)

	popped, stack := l.rewriteStack[len(l.rewriteStack)-1], l.rewriteStack[:len(l.rewriteStack)-1]
	l.rewriteStack = stack

	if relationDef != nil {
		l.currentRelation.Operator = popped.Operator
		l.currentRelation.Rewrites = append(popped.Rewrites, relationDef) //nolint:gocritic
	}
}

func (l *OpenFgaDslListener) EnterRelationDefPartials(ctx *parser.RelationDefPartialsContext) {
	switch {
	case (len(ctx.AllOR()) > 0):
		l.currentRelation.Operator = RELATION_DEFINITION_OPERATOR_OR
	case (len(ctx.AllAND()) > 0):
		l.currentRelation.Operator = RELATION_DEFINITION_OPERATOR_AND
	case (ctx.BUT_NOT() != nil):
		l.currentRelation.Operator = RELATION_DEFINITION_OPERATOR_BUT_NOT
	}
}

//// Error Handling

type OpenFgaDslSyntaxErrorMetadata struct {
	symbol      string
	start, stop int
}

type OpenFgaDslSyntaxError struct {
	line, column int
	msg          string
	metadata     *OpenFgaDslSyntaxErrorMetadata
	e            antlr.RecognitionException //nolint:unused
}

func (err *OpenFgaDslSyntaxError) Error() string {
	return fmt.Sprintf("syntax error at line=%d, column=%d: %s", err.line, err.column, err.msg)
}

type OpenFgaDslSyntaxMultipleError struct {
	Errors []error
}

func (err *OpenFgaDslSyntaxMultipleError) Unwrap() []error {
	return err.Errors
}

func (err *OpenFgaDslSyntaxMultipleError) Error() string {
	errors := err.Errors

	pluralS := ""
	if len(errors) > 1 {
		pluralS = "s"
	}

	errorsString := []string{}
	for _, item := range errors {
		errorsString = append(errorsString, item.Error())
	}

	return fmt.Sprintf("%d error%s occurred:\n\t* %s\n\n", len(errors), pluralS, strings.Join(errorsString, "\n\t* "))
}

type OpenFgaDslErrorListener struct {
	*antlr.DefaultErrorListener // Embed default which ensures we fit the interface
	Errors                      *OpenFgaDslSyntaxMultipleError
}

func newOpenFgaDslErrorListener() *OpenFgaDslErrorListener {
	return new(OpenFgaDslErrorListener)
}

func (c *OpenFgaDslErrorListener) SyntaxError(
	_ antlr.Recognizer,
	offendingSymbol interface{},
	line, // line is one based, i.e. the first line will be 1
	column int, // column is zero based, i.e. the first column will be 0
	msg string,
	_ antlr.RecognitionException,
) {
	var metadata *OpenFgaDslSyntaxErrorMetadata

	if offendingSymbol != nil {
		symbol, ok := offendingSymbol.(*antlr.CommonToken)
		if ok {
			metadata = &OpenFgaDslSyntaxErrorMetadata{
				symbol: symbol.GetText(),
				start:  symbol.GetStart(),
				stop:   symbol.GetStop(),
			}
		}
	}

	if c.Errors == nil {
		c.Errors = &OpenFgaDslSyntaxMultipleError{}
	}

	c.Errors.Errors = append(c.Errors.Errors, &OpenFgaDslSyntaxError{
		line:     line - 1,
		column:   column,
		msg:      msg,
		metadata: metadata,
	})
}

///

func ParseDSL(data string) (*OpenFgaDslListener, *OpenFgaDslErrorListener) {
	cleanedLines := []string{}

	for _, line := range strings.Split(data, "\n") {
		cleanedLine := ""

		switch {
		case len(strings.TrimLeft(line, " ")) == 0:
			// do nothing, it's an empty line
		case strings.TrimLeft(line, " ")[0:1] == "#":
			cleanedLine = ""
		default:
			cleanedLine = strings.TrimRight(strings.Split(line, " #")[0], " ")
		}

		cleanedLines = append(cleanedLines, cleanedLine)
	}

	cleanedData := strings.TrimRight(strings.Join(cleanedLines, "\n"), "\n")
	inputStream := antlr.NewInputStream(cleanedData)
	errorListener := newOpenFgaDslErrorListener()

	// Create the Lexer
	lexer := parser.NewOpenFGALexer(inputStream)
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(errorListener)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)

	// Create the Parser
	fgaParser := parser.NewOpenFGAParser(stream)
	fgaParser.RemoveErrorListeners()
	fgaParser.AddErrorListener(errorListener)

	listener := newOpenFgaDslListener()
	antlr.ParseTreeWalkerDefault.Walk(listener, fgaParser.Main())

	return listener, errorListener
}

// TransformDSLToProto - Converts models authored in FGA DSL syntax to the OpenFGA Authorization Model Protobuf format.
func TransformDSLToProto(data string) (*fgav1.AuthorizationModel, error) {
	listener, errorListener := ParseDSL(data)

	if errorListener.Errors != nil {
		return nil, errorListener.Errors
	}

	return &listener.authorizationModel, nil
}

// MustTransformDSLToProto - Calls TransformDSLToProto - panics if the error fails.
func MustTransformDSLToProto(data string) *fgav1.AuthorizationModel {
	model, err := TransformDSLToProto(data)
	if err != nil {
		panic(err)
	}

	return model
}

// TransformDSLToJSON - Converts models authored in FGA DSL syntax to the json syntax accepted by the OpenFGA API.
func TransformDSLToJSON(data string) (string, error) {
	model, err := TransformDSLToProto(data)
	if err != nil {
		return "", err
	}

	bytes, err := protojson.Marshal(model)
	if err != nil {
		return "", fmt.Errorf("failed to marshal due to %w", err)
	}

	return string(bytes), nil
}

// MustTransformDSLToJSON - Calls TransformDSLToJSON - panics if the error fails.
func MustTransformDSLToJSON(data string) string {
	jsonString, err := TransformDSLToJSON(data)
	if err != nil {
		panic(err)
	}

	return jsonString
}

// TransformModularDSLToProto - Converts a part of a modular model in DSL syntax to the json syntax accepted by
// OpenFGA API and also returns the type definitions that are extended in the DSL if any are.
func TransformModularDSLToProto(data string) (*fgav1.AuthorizationModel, map[string]*fgav1.TypeDefinition, error) {
	listener, errorListener := ParseDSL(data)

	if errorListener.Errors != nil {
		return nil, nil, errorListener.Errors
	}

	return &listener.authorizationModel, listener.typeDefExtensions, nil
}
