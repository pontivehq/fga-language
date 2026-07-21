// Code generated from /app/FGAParser.g4 by ANTLR 4.13.1. DO NOT EDIT.

package parser // FGAParser

import "github.com/antlr4-go/antlr/v4"

// BaseFGAParserListener is a complete listener for a parse tree produced by FGAParser.
type BaseFGAParserListener struct{}

var _ FGAParserListener = &BaseFGAParserListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseFGAParserListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseFGAParserListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseFGAParserListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseFGAParserListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterMain is called when production main is entered.
func (s *BaseFGAParserListener) EnterMain(ctx *MainContext) {}

// ExitMain is called when production main is exited.
func (s *BaseFGAParserListener) ExitMain(ctx *MainContext) {}

// EnterModelHeader is called when production modelHeader is entered.
func (s *BaseFGAParserListener) EnterModelHeader(ctx *ModelHeaderContext) {}

// ExitModelHeader is called when production modelHeader is exited.
func (s *BaseFGAParserListener) ExitModelHeader(ctx *ModelHeaderContext) {}

// EnterModuleHeader is called when production moduleHeader is entered.
func (s *BaseFGAParserListener) EnterModuleHeader(ctx *ModuleHeaderContext) {}

// ExitModuleHeader is called when production moduleHeader is exited.
func (s *BaseFGAParserListener) ExitModuleHeader(ctx *ModuleHeaderContext) {}

// EnterTypeDefs is called when production typeDefs is entered.
func (s *BaseFGAParserListener) EnterTypeDefs(ctx *TypeDefsContext) {}

// ExitTypeDefs is called when production typeDefs is exited.
func (s *BaseFGAParserListener) ExitTypeDefs(ctx *TypeDefsContext) {}

// EnterTypeDef is called when production typeDef is entered.
func (s *BaseFGAParserListener) EnterTypeDef(ctx *TypeDefContext) {}

// ExitTypeDef is called when production typeDef is exited.
func (s *BaseFGAParserListener) ExitTypeDef(ctx *TypeDefContext) {}

// EnterRelationDeclaration is called when production relationDeclaration is entered.
func (s *BaseFGAParserListener) EnterRelationDeclaration(ctx *RelationDeclarationContext) {}

// ExitRelationDeclaration is called when production relationDeclaration is exited.
func (s *BaseFGAParserListener) ExitRelationDeclaration(ctx *RelationDeclarationContext) {}

// EnterRelationName is called when production relationName is entered.
func (s *BaseFGAParserListener) EnterRelationName(ctx *RelationNameContext) {}

// ExitRelationName is called when production relationName is exited.
func (s *BaseFGAParserListener) ExitRelationName(ctx *RelationNameContext) {}

// EnterRelationDef is called when production relationDef is entered.
func (s *BaseFGAParserListener) EnterRelationDef(ctx *RelationDefContext) {}

// ExitRelationDef is called when production relationDef is exited.
func (s *BaseFGAParserListener) ExitRelationDef(ctx *RelationDefContext) {}

// EnterRelationDefNoDirect is called when production relationDefNoDirect is entered.
func (s *BaseFGAParserListener) EnterRelationDefNoDirect(ctx *RelationDefNoDirectContext) {}

// ExitRelationDefNoDirect is called when production relationDefNoDirect is exited.
func (s *BaseFGAParserListener) ExitRelationDefNoDirect(ctx *RelationDefNoDirectContext) {}

// EnterRelationDefPartials is called when production relationDefPartials is entered.
func (s *BaseFGAParserListener) EnterRelationDefPartials(ctx *RelationDefPartialsContext) {}

// ExitRelationDefPartials is called when production relationDefPartials is exited.
func (s *BaseFGAParserListener) ExitRelationDefPartials(ctx *RelationDefPartialsContext) {}

// EnterRelationDefGrouping is called when production relationDefGrouping is entered.
func (s *BaseFGAParserListener) EnterRelationDefGrouping(ctx *RelationDefGroupingContext) {}

// ExitRelationDefGrouping is called when production relationDefGrouping is exited.
func (s *BaseFGAParserListener) ExitRelationDefGrouping(ctx *RelationDefGroupingContext) {}

// EnterRelationRecurse is called when production relationRecurse is entered.
func (s *BaseFGAParserListener) EnterRelationRecurse(ctx *RelationRecurseContext) {}

// ExitRelationRecurse is called when production relationRecurse is exited.
func (s *BaseFGAParserListener) ExitRelationRecurse(ctx *RelationRecurseContext) {}

// EnterRelationRecurseNoDirect is called when production relationRecurseNoDirect is entered.
func (s *BaseFGAParserListener) EnterRelationRecurseNoDirect(ctx *RelationRecurseNoDirectContext) {}

// ExitRelationRecurseNoDirect is called when production relationRecurseNoDirect is exited.
func (s *BaseFGAParserListener) ExitRelationRecurseNoDirect(ctx *RelationRecurseNoDirectContext) {}

// EnterRelationDefDirectAssignment is called when production relationDefDirectAssignment is entered.
func (s *BaseFGAParserListener) EnterRelationDefDirectAssignment(ctx *RelationDefDirectAssignmentContext) {
}

// ExitRelationDefDirectAssignment is called when production relationDefDirectAssignment is exited.
func (s *BaseFGAParserListener) ExitRelationDefDirectAssignment(ctx *RelationDefDirectAssignmentContext) {
}

// EnterRelationDefRewrite is called when production relationDefRewrite is entered.
func (s *BaseFGAParserListener) EnterRelationDefRewrite(ctx *RelationDefRewriteContext) {}

// ExitRelationDefRewrite is called when production relationDefRewrite is exited.
func (s *BaseFGAParserListener) ExitRelationDefRewrite(ctx *RelationDefRewriteContext) {}

// EnterRelationDefTypeRestriction is called when production relationDefTypeRestriction is entered.
func (s *BaseFGAParserListener) EnterRelationDefTypeRestriction(ctx *RelationDefTypeRestrictionContext) {
}

// ExitRelationDefTypeRestriction is called when production relationDefTypeRestriction is exited.
func (s *BaseFGAParserListener) ExitRelationDefTypeRestriction(ctx *RelationDefTypeRestrictionContext) {
}

// EnterRelationDefTypeRestrictionBase is called when production relationDefTypeRestrictionBase is entered.
func (s *BaseFGAParserListener) EnterRelationDefTypeRestrictionBase(ctx *RelationDefTypeRestrictionBaseContext) {
}

// ExitRelationDefTypeRestrictionBase is called when production relationDefTypeRestrictionBase is exited.
func (s *BaseFGAParserListener) ExitRelationDefTypeRestrictionBase(ctx *RelationDefTypeRestrictionBaseContext) {
}

// EnterConditions is called when production conditions is entered.
func (s *BaseFGAParserListener) EnterConditions(ctx *ConditionsContext) {}

// ExitConditions is called when production conditions is exited.
func (s *BaseFGAParserListener) ExitConditions(ctx *ConditionsContext) {}

// EnterCondition is called when production condition is entered.
func (s *BaseFGAParserListener) EnterCondition(ctx *ConditionContext) {}

// ExitCondition is called when production condition is exited.
func (s *BaseFGAParserListener) ExitCondition(ctx *ConditionContext) {}

// EnterConditionName is called when production conditionName is entered.
func (s *BaseFGAParserListener) EnterConditionName(ctx *ConditionNameContext) {}

// ExitConditionName is called when production conditionName is exited.
func (s *BaseFGAParserListener) ExitConditionName(ctx *ConditionNameContext) {}

// EnterConditionParameter is called when production conditionParameter is entered.
func (s *BaseFGAParserListener) EnterConditionParameter(ctx *ConditionParameterContext) {}

// ExitConditionParameter is called when production conditionParameter is exited.
func (s *BaseFGAParserListener) ExitConditionParameter(ctx *ConditionParameterContext) {}

// EnterParameterName is called when production parameterName is entered.
func (s *BaseFGAParserListener) EnterParameterName(ctx *ParameterNameContext) {}

// ExitParameterName is called when production parameterName is exited.
func (s *BaseFGAParserListener) ExitParameterName(ctx *ParameterNameContext) {}

// EnterParameterType is called when production parameterType is entered.
func (s *BaseFGAParserListener) EnterParameterType(ctx *ParameterTypeContext) {}

// ExitParameterType is called when production parameterType is exited.
func (s *BaseFGAParserListener) ExitParameterType(ctx *ParameterTypeContext) {}

// EnterMultiLineComment is called when production multiLineComment is entered.
func (s *BaseFGAParserListener) EnterMultiLineComment(ctx *MultiLineCommentContext) {}

// ExitMultiLineComment is called when production multiLineComment is exited.
func (s *BaseFGAParserListener) ExitMultiLineComment(ctx *MultiLineCommentContext) {}

// EnterIdentifier is called when production identifier is entered.
func (s *BaseFGAParserListener) EnterIdentifier(ctx *IdentifierContext) {}

// ExitIdentifier is called when production identifier is exited.
func (s *BaseFGAParserListener) ExitIdentifier(ctx *IdentifierContext) {}

// EnterExtended_identifier is called when production extended_identifier is entered.
func (s *BaseFGAParserListener) EnterExtended_identifier(ctx *Extended_identifierContext) {}

// ExitExtended_identifier is called when production extended_identifier is exited.
func (s *BaseFGAParserListener) ExitExtended_identifier(ctx *Extended_identifierContext) {}

// EnterConditionExpression is called when production conditionExpression is entered.
func (s *BaseFGAParserListener) EnterConditionExpression(ctx *ConditionExpressionContext) {}

// ExitConditionExpression is called when production conditionExpression is exited.
func (s *BaseFGAParserListener) ExitConditionExpression(ctx *ConditionExpressionContext) {}
