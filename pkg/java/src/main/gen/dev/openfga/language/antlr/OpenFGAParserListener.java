// Generated from /app/FGAParser.g4 by ANTLR 4.13.1
package dev.fga.language.antlr;
import org.antlr.v4.runtime.tree.ParseTreeListener;

/**
 * This interface defines a complete listener for a parse tree produced by
 * {@link FGAParser}.
 */
public interface FGAParserListener extends ParseTreeListener {
	/**
	 * Enter a parse tree produced by {@link FGAParser#main}.
	 * @param ctx the parse tree
	 */
	void enterMain(FGAParser.MainContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#main}.
	 * @param ctx the parse tree
	 */
	void exitMain(FGAParser.MainContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#modelHeader}.
	 * @param ctx the parse tree
	 */
	void enterModelHeader(FGAParser.ModelHeaderContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#modelHeader}.
	 * @param ctx the parse tree
	 */
	void exitModelHeader(FGAParser.ModelHeaderContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#moduleHeader}.
	 * @param ctx the parse tree
	 */
	void enterModuleHeader(FGAParser.ModuleHeaderContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#moduleHeader}.
	 * @param ctx the parse tree
	 */
	void exitModuleHeader(FGAParser.ModuleHeaderContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#typeDefs}.
	 * @param ctx the parse tree
	 */
	void enterTypeDefs(FGAParser.TypeDefsContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#typeDefs}.
	 * @param ctx the parse tree
	 */
	void exitTypeDefs(FGAParser.TypeDefsContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#typeDef}.
	 * @param ctx the parse tree
	 */
	void enterTypeDef(FGAParser.TypeDefContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#typeDef}.
	 * @param ctx the parse tree
	 */
	void exitTypeDef(FGAParser.TypeDefContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationDeclaration}.
	 * @param ctx the parse tree
	 */
	void enterRelationDeclaration(FGAParser.RelationDeclarationContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationDeclaration}.
	 * @param ctx the parse tree
	 */
	void exitRelationDeclaration(FGAParser.RelationDeclarationContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationName}.
	 * @param ctx the parse tree
	 */
	void enterRelationName(FGAParser.RelationNameContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationName}.
	 * @param ctx the parse tree
	 */
	void exitRelationName(FGAParser.RelationNameContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationDef}.
	 * @param ctx the parse tree
	 */
	void enterRelationDef(FGAParser.RelationDefContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationDef}.
	 * @param ctx the parse tree
	 */
	void exitRelationDef(FGAParser.RelationDefContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationDefNoDirect}.
	 * @param ctx the parse tree
	 */
	void enterRelationDefNoDirect(FGAParser.RelationDefNoDirectContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationDefNoDirect}.
	 * @param ctx the parse tree
	 */
	void exitRelationDefNoDirect(FGAParser.RelationDefNoDirectContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationDefPartials}.
	 * @param ctx the parse tree
	 */
	void enterRelationDefPartials(FGAParser.RelationDefPartialsContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationDefPartials}.
	 * @param ctx the parse tree
	 */
	void exitRelationDefPartials(FGAParser.RelationDefPartialsContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationDefGrouping}.
	 * @param ctx the parse tree
	 */
	void enterRelationDefGrouping(FGAParser.RelationDefGroupingContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationDefGrouping}.
	 * @param ctx the parse tree
	 */
	void exitRelationDefGrouping(FGAParser.RelationDefGroupingContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationRecurse}.
	 * @param ctx the parse tree
	 */
	void enterRelationRecurse(FGAParser.RelationRecurseContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationRecurse}.
	 * @param ctx the parse tree
	 */
	void exitRelationRecurse(FGAParser.RelationRecurseContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationRecurseNoDirect}.
	 * @param ctx the parse tree
	 */
	void enterRelationRecurseNoDirect(FGAParser.RelationRecurseNoDirectContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationRecurseNoDirect}.
	 * @param ctx the parse tree
	 */
	void exitRelationRecurseNoDirect(FGAParser.RelationRecurseNoDirectContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationDefDirectAssignment}.
	 * @param ctx the parse tree
	 */
	void enterRelationDefDirectAssignment(FGAParser.RelationDefDirectAssignmentContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationDefDirectAssignment}.
	 * @param ctx the parse tree
	 */
	void exitRelationDefDirectAssignment(FGAParser.RelationDefDirectAssignmentContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationDefRewrite}.
	 * @param ctx the parse tree
	 */
	void enterRelationDefRewrite(FGAParser.RelationDefRewriteContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationDefRewrite}.
	 * @param ctx the parse tree
	 */
	void exitRelationDefRewrite(FGAParser.RelationDefRewriteContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationDefTypeRestriction}.
	 * @param ctx the parse tree
	 */
	void enterRelationDefTypeRestriction(FGAParser.RelationDefTypeRestrictionContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationDefTypeRestriction}.
	 * @param ctx the parse tree
	 */
	void exitRelationDefTypeRestriction(FGAParser.RelationDefTypeRestrictionContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#relationDefTypeRestrictionBase}.
	 * @param ctx the parse tree
	 */
	void enterRelationDefTypeRestrictionBase(FGAParser.RelationDefTypeRestrictionBaseContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#relationDefTypeRestrictionBase}.
	 * @param ctx the parse tree
	 */
	void exitRelationDefTypeRestrictionBase(FGAParser.RelationDefTypeRestrictionBaseContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#conditions}.
	 * @param ctx the parse tree
	 */
	void enterConditions(FGAParser.ConditionsContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#conditions}.
	 * @param ctx the parse tree
	 */
	void exitConditions(FGAParser.ConditionsContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#condition}.
	 * @param ctx the parse tree
	 */
	void enterCondition(FGAParser.ConditionContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#condition}.
	 * @param ctx the parse tree
	 */
	void exitCondition(FGAParser.ConditionContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#conditionName}.
	 * @param ctx the parse tree
	 */
	void enterConditionName(FGAParser.ConditionNameContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#conditionName}.
	 * @param ctx the parse tree
	 */
	void exitConditionName(FGAParser.ConditionNameContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#conditionParameter}.
	 * @param ctx the parse tree
	 */
	void enterConditionParameter(FGAParser.ConditionParameterContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#conditionParameter}.
	 * @param ctx the parse tree
	 */
	void exitConditionParameter(FGAParser.ConditionParameterContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#parameterName}.
	 * @param ctx the parse tree
	 */
	void enterParameterName(FGAParser.ParameterNameContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#parameterName}.
	 * @param ctx the parse tree
	 */
	void exitParameterName(FGAParser.ParameterNameContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#parameterType}.
	 * @param ctx the parse tree
	 */
	void enterParameterType(FGAParser.ParameterTypeContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#parameterType}.
	 * @param ctx the parse tree
	 */
	void exitParameterType(FGAParser.ParameterTypeContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#multiLineComment}.
	 * @param ctx the parse tree
	 */
	void enterMultiLineComment(FGAParser.MultiLineCommentContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#multiLineComment}.
	 * @param ctx the parse tree
	 */
	void exitMultiLineComment(FGAParser.MultiLineCommentContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#identifier}.
	 * @param ctx the parse tree
	 */
	void enterIdentifier(FGAParser.IdentifierContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#identifier}.
	 * @param ctx the parse tree
	 */
	void exitIdentifier(FGAParser.IdentifierContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#extended_identifier}.
	 * @param ctx the parse tree
	 */
	void enterExtended_identifier(FGAParser.Extended_identifierContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#extended_identifier}.
	 * @param ctx the parse tree
	 */
	void exitExtended_identifier(FGAParser.Extended_identifierContext ctx);
	/**
	 * Enter a parse tree produced by {@link FGAParser#conditionExpression}.
	 * @param ctx the parse tree
	 */
	void enterConditionExpression(FGAParser.ConditionExpressionContext ctx);
	/**
	 * Exit a parse tree produced by {@link FGAParser#conditionExpression}.
	 * @param ctx the parse tree
	 */
	void exitConditionExpression(FGAParser.ConditionExpressionContext ctx);
}