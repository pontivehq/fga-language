package dev.fga.language.errors;

public class UnsupportedDSLNestingException extends RuntimeException {
    public UnsupportedDSLNestingException(String typeName, String relationName) {
        super(String.format(
                "the '%s' relation definition under the '%s' type is not supported by the FGA DSL syntax yet",
                relationName, typeName));
    }
}
