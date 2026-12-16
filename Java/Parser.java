import java.util.ArrayList;
import java.util.List;

public class Parser {
    private final List<Lexer.Token> tokens;
    private int i = 0;

    public Parser(List<Lexer.Token> tokens) {
        this.tokens = tokens;
    }

    private Lexer.Token peek() {
        return tokens.get(i);
    }

    private Lexer.Token advance() {
        return tokens.get(i++);
    }

    private Lexer.Token expect(String kind) {
        Lexer.Token tok = peek();
        if (!tok.kind.equals(kind)) {
            throw new Errors.YASLParseError(tok.line, tok.col,
                    "expected " + kind + ", got " + tok.kind);
        }
        return advance();
    }

    private void skipSeparators() {
        while (peek().kind.equals("NEWLINE") || peek().kind.equals(",")) {
            advance();
        }
    }

    public Ast.Document parseDocument() {
        Ast.Document doc = new Ast.Document();
        
        // Grab root comment before skipping newlines
        if (peek().kind.equals("NEWLINE") && peek().comment != null) {
            doc.comment = peek().comment;
            peek().comment = null;
        } else if (peek().comment != null) {
            doc.comment = peek().comment;
            peek().comment = null;
        }

        skipSeparators();
        doc.entries = parseEntriesUntil("EOF");
        return doc;
    }

    private List<Ast.Entry> parseEntriesUntil(String endKind) {
        List<Ast.Entry> entries = new ArrayList<>();
        while (!peek().kind.equals(endKind)) {
            skipSeparators();
            if (peek().kind.equals(endKind)) break;
            entries.add(parseEntry());
        }
        return entries;
    }

    private Ast.Entry parseEntry() {
        Lexer.Token tok = peek();
        int l = tok.line, cl = tok.col;
        String comment = tok.comment;
        advance();

        if (tok.kind.equals("INCLUDE")) {
            return new Ast.Entry("", "bare", new Ast.IncludeNode((String) tok.value), comment, l, cl);
        }

        if (tok.kind.equals("WORD") || tok.kind.equals("STRING")) {
            String key;
            String style;
            if (tok.kind.equals("WORD")) {
                key = (String) tok.value;
                style = "bare";
            } else {
                String[] arr = (String[]) tok.value;
                key = arr[0];
                style = arr[1];
            }

            if (peek().kind.equals("{")) {
                advance();
                Ast.ObjectNode obj = new Ast.ObjectNode();
                obj.entries = parseEntriesUntil("}");
                expect("}");
                return new Ast.Entry(key, style, obj, comment, l, cl);
            }

            expect(":");
            Ast.Node val = parseValue();
            return new Ast.Entry(key, style, val, comment, l, cl);
        }

        throw new Errors.YASLParseError(l, cl, "expected key or @include, got " + tok.kind);
    }

    private Ast.Node parseValue() {
        Lexer.Token tok = advance();
        switch (tok.kind) {
            case "{": {
                Ast.ObjectNode obj = new Ast.ObjectNode();
                obj.entries = parseEntriesUntil("}");
                expect("}");
                return obj;
            }
            case "[": {
                Ast.ArrayNode arr = new Ast.ArrayNode();
                while (true) {
                    skipSeparators();
                    if (peek().kind.equals("]")) break;
                    arr.items.add(parseValue());
                }
                expect("]");
                return arr;
            }
            case "STRING": {
                String[] arr = (String[]) tok.value;
                return new Ast.StringNode(arr[0], arr[1]);
            }
            case "NUMBER": {
                if (tok.value instanceof Long) return new Ast.IntNode((Long) tok.value);
                return new Ast.FloatNode((Double) tok.value);
            }
            case "BOOL":
                return new Ast.BoolNode((Boolean) tok.value);
            case "NULL":
                return new Ast.NullNode();
            case "ANCHOR": {
                Ast.Node val = parseValue();
                return new Ast.AnchorNode((String) tok.value, val);
            }
            case "REF":
                return new Ast.RefNode((String) tok.value);
            case "WORD":
                return new Ast.StringNode((String) tok.value, "bare");
            default:
                throw new Errors.YASLParseError(tok.line, tok.col, "expected value, got " + tok.kind);
        }
    }
}