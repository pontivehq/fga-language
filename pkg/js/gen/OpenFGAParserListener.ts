// Generated from /app/FGAParser.g4 by ANTLR 4.13.1

import {ParseTreeListener} from "antlr4";


import { MainContext } from "./FGAParser";
import { ModelHeaderContext } from "./FGAParser";
import { ModuleHeaderContext } from "./FGAParser";
import { TypeDefsContext } from "./FGAParser";
import { TypeDefContext } from "./FGAParser";
import { RelationDeclarationContext } from "./FGAParser";
import { RelationNameContext } from "./FGAParser";
import { RelationDefContext } from "./FGAParser";
import { RelationDefNoDirectContext } from "./FGAParser";
import { RelationDefPartialsContext } from "./FGAParser";
import { RelationDefGroupingContext } from "./FGAParser";
import { RelationRecurseContext } from "./FGAParser";
import { RelationRecurseNoDirectContext } from "./FGAParser";
import { RelationDefDirectAssignmentContext } from "./FGAParser";
import { RelationDefRewriteContext } from "./FGAParser";
import { RelationDefTypeRestrictionContext } from "./FGAParser";
import { RelationDefTypeRestrictionBaseContext } from "./FGAParser";
import { ConditionsContext } from "./FGAParser";
import { ConditionContext } from "./FGAParser";
import { ConditionNameContext } from "./FGAParser";
import { ConditionParameterContext } from "./FGAParser";
import { ParameterNameContext } from "./FGAParser";
import { ParameterTypeContext } from "./FGAParser";
import { MultiLineCommentContext } from "./FGAParser";
import { IdentifierContext } from "./FGAParser";
import { Extended_identifierContext } from "./FGAParser";
import { ConditionExpressionContext } from "./FGAParser";


/**
 * This interface defines a complete listener for a parse tree produced by
 * `FGAParser`.
 */
export default class FGAParserListener extends ParseTreeListener {
	/**
	 * Enter a parse tree produced by `FGAParser.main`.
	 * @param ctx the parse tree
	 */
	enterMain?: (ctx: MainContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.main`.
	 * @param ctx the parse tree
	 */
	exitMain?: (ctx: MainContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.modelHeader`.
	 * @param ctx the parse tree
	 */
	enterModelHeader?: (ctx: ModelHeaderContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.modelHeader`.
	 * @param ctx the parse tree
	 */
	exitModelHeader?: (ctx: ModelHeaderContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.moduleHeader`.
	 * @param ctx the parse tree
	 */
	enterModuleHeader?: (ctx: ModuleHeaderContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.moduleHeader`.
	 * @param ctx the parse tree
	 */
	exitModuleHeader?: (ctx: ModuleHeaderContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.typeDefs`.
	 * @param ctx the parse tree
	 */
	enterTypeDefs?: (ctx: TypeDefsContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.typeDefs`.
	 * @param ctx the parse tree
	 */
	exitTypeDefs?: (ctx: TypeDefsContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.typeDef`.
	 * @param ctx the parse tree
	 */
	enterTypeDef?: (ctx: TypeDefContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.typeDef`.
	 * @param ctx the parse tree
	 */
	exitTypeDef?: (ctx: TypeDefContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationDeclaration`.
	 * @param ctx the parse tree
	 */
	enterRelationDeclaration?: (ctx: RelationDeclarationContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationDeclaration`.
	 * @param ctx the parse tree
	 */
	exitRelationDeclaration?: (ctx: RelationDeclarationContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationName`.
	 * @param ctx the parse tree
	 */
	enterRelationName?: (ctx: RelationNameContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationName`.
	 * @param ctx the parse tree
	 */
	exitRelationName?: (ctx: RelationNameContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationDef`.
	 * @param ctx the parse tree
	 */
	enterRelationDef?: (ctx: RelationDefContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationDef`.
	 * @param ctx the parse tree
	 */
	exitRelationDef?: (ctx: RelationDefContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationDefNoDirect`.
	 * @param ctx the parse tree
	 */
	enterRelationDefNoDirect?: (ctx: RelationDefNoDirectContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationDefNoDirect`.
	 * @param ctx the parse tree
	 */
	exitRelationDefNoDirect?: (ctx: RelationDefNoDirectContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationDefPartials`.
	 * @param ctx the parse tree
	 */
	enterRelationDefPartials?: (ctx: RelationDefPartialsContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationDefPartials`.
	 * @param ctx the parse tree
	 */
	exitRelationDefPartials?: (ctx: RelationDefPartialsContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationDefGrouping`.
	 * @param ctx the parse tree
	 */
	enterRelationDefGrouping?: (ctx: RelationDefGroupingContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationDefGrouping`.
	 * @param ctx the parse tree
	 */
	exitRelationDefGrouping?: (ctx: RelationDefGroupingContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationRecurse`.
	 * @param ctx the parse tree
	 */
	enterRelationRecurse?: (ctx: RelationRecurseContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationRecurse`.
	 * @param ctx the parse tree
	 */
	exitRelationRecurse?: (ctx: RelationRecurseContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationRecurseNoDirect`.
	 * @param ctx the parse tree
	 */
	enterRelationRecurseNoDirect?: (ctx: RelationRecurseNoDirectContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationRecurseNoDirect`.
	 * @param ctx the parse tree
	 */
	exitRelationRecurseNoDirect?: (ctx: RelationRecurseNoDirectContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationDefDirectAssignment`.
	 * @param ctx the parse tree
	 */
	enterRelationDefDirectAssignment?: (ctx: RelationDefDirectAssignmentContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationDefDirectAssignment`.
	 * @param ctx the parse tree
	 */
	exitRelationDefDirectAssignment?: (ctx: RelationDefDirectAssignmentContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationDefRewrite`.
	 * @param ctx the parse tree
	 */
	enterRelationDefRewrite?: (ctx: RelationDefRewriteContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationDefRewrite`.
	 * @param ctx the parse tree
	 */
	exitRelationDefRewrite?: (ctx: RelationDefRewriteContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationDefTypeRestriction`.
	 * @param ctx the parse tree
	 */
	enterRelationDefTypeRestriction?: (ctx: RelationDefTypeRestrictionContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationDefTypeRestriction`.
	 * @param ctx the parse tree
	 */
	exitRelationDefTypeRestriction?: (ctx: RelationDefTypeRestrictionContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.relationDefTypeRestrictionBase`.
	 * @param ctx the parse tree
	 */
	enterRelationDefTypeRestrictionBase?: (ctx: RelationDefTypeRestrictionBaseContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.relationDefTypeRestrictionBase`.
	 * @param ctx the parse tree
	 */
	exitRelationDefTypeRestrictionBase?: (ctx: RelationDefTypeRestrictionBaseContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.conditions`.
	 * @param ctx the parse tree
	 */
	enterConditions?: (ctx: ConditionsContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.conditions`.
	 * @param ctx the parse tree
	 */
	exitConditions?: (ctx: ConditionsContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.condition`.
	 * @param ctx the parse tree
	 */
	enterCondition?: (ctx: ConditionContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.condition`.
	 * @param ctx the parse tree
	 */
	exitCondition?: (ctx: ConditionContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.conditionName`.
	 * @param ctx the parse tree
	 */
	enterConditionName?: (ctx: ConditionNameContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.conditionName`.
	 * @param ctx the parse tree
	 */
	exitConditionName?: (ctx: ConditionNameContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.conditionParameter`.
	 * @param ctx the parse tree
	 */
	enterConditionParameter?: (ctx: ConditionParameterContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.conditionParameter`.
	 * @param ctx the parse tree
	 */
	exitConditionParameter?: (ctx: ConditionParameterContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.parameterName`.
	 * @param ctx the parse tree
	 */
	enterParameterName?: (ctx: ParameterNameContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.parameterName`.
	 * @param ctx the parse tree
	 */
	exitParameterName?: (ctx: ParameterNameContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.parameterType`.
	 * @param ctx the parse tree
	 */
	enterParameterType?: (ctx: ParameterTypeContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.parameterType`.
	 * @param ctx the parse tree
	 */
	exitParameterType?: (ctx: ParameterTypeContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.multiLineComment`.
	 * @param ctx the parse tree
	 */
	enterMultiLineComment?: (ctx: MultiLineCommentContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.multiLineComment`.
	 * @param ctx the parse tree
	 */
	exitMultiLineComment?: (ctx: MultiLineCommentContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.identifier`.
	 * @param ctx the parse tree
	 */
	enterIdentifier?: (ctx: IdentifierContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.identifier`.
	 * @param ctx the parse tree
	 */
	exitIdentifier?: (ctx: IdentifierContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.extended_identifier`.
	 * @param ctx the parse tree
	 */
	enterExtended_identifier?: (ctx: Extended_identifierContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.extended_identifier`.
	 * @param ctx the parse tree
	 */
	exitExtended_identifier?: (ctx: Extended_identifierContext) => void;
	/**
	 * Enter a parse tree produced by `FGAParser.conditionExpression`.
	 * @param ctx the parse tree
	 */
	enterConditionExpression?: (ctx: ConditionExpressionContext) => void;
	/**
	 * Exit a parse tree produced by `FGAParser.conditionExpression`.
	 * @param ctx the parse tree
	 */
	exitConditionExpression?: (ctx: ConditionExpressionContext) => void;
}

