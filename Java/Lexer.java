import java.util.ArrayList;
import java.util.List;

public class Lexer {
    public static class Token {
        public String kind;
        public Object value;
        public int line;
        public int col;
        public String comment;

        public Token(String kind, Object value, int line, int col, String comment) {
            this.kind = kind;
            this.value = value;
            this.line = line;
            this.col = col;
            this.comment = comment;
        }
    }

    private final String src;
    private int pos = 0;
    private int line = 1;
    private int col = 1;
    private String lastComment = null;

    public Lexer(String src) {
        this.src = src;
    }

    private char peek(int offset) {
        int i = pos + offset;
        return i < src.length() ? src.charAt(i) : '\0';
    }

    private char advance() {
        char c = src.charAt(pos++);
        if (c == '\n') {
            line++;
            col = 1;
        } else {
            col++;
        }
        return c;
    }

    private Errors.YASLParseError error(String msg) {
        return new Errors.YASLParseError(line, col, msg);
    }

    private void skipWsAndComments() {
        while (pos < src.length()) {
            char c = peek(0);
            if (c == ' ' || c == '\t' || c == '\r') {
                advance();
            } else if (c == '>' && peek(1) == '>') {
                readComment();
            } else {
                break;
            }
        }
    }

    private void readComment() {
        int sl = line, sc = col;
        advance(); advance();
        StringBuilder buf = new StringBuilder();
        while (pos < src.length()) {
            if (peek(0) == '<' && peek(1) == '<') {
                advance(); advance();
                lastComment = buf.toString().trim();
                return;
            }
            buf.append(advance());
        }
        throw new Errors.YASLParseError(sl, sc, "unterminated comment");
    }

    public List<Token> tokenize() {
        List<Token> tokens = new ArrayList<>();
        while (true) {
            skipWsAndComments();
            if (pos >= src.length()) {
                tokens.add(new Token("EOF", null, line, col, null));
                return tokens;
            }

            int l = line, c = col;
            if (peek(0) == '\n') {
                advance();
                tokens.add(new Token("NEWLINE", null, l, c, lastComment));
                lastComment = null;
                continue;
            }

            Token tok = nextToken();
            tok.comment = lastComment;
            lastComment = null;
            tokens.add(tok);
        }
    }

    private Token nextToken() {
        char c = peek(0);
        int l = line, cl = col;

        if ("{}[]:,=".indexOf(c) >= 0) {
            advance();
            return new Token(String.valueOf(c), String.valueOf(c), l, cl, null);
        }
        if (c == '&') {
            advance();
            return new Token("ANCHOR", readBareWord(), l, cl, null);
        }
        if (c == '*') {
            advance();
            return new Token("REF", readBareWord(), l, cl, null);
        }
        if (c == '@') {
            advance();
            String word = readBareWord();
            if (!word.equals("include")) throw error("unknown directive '@" + word + "'");
            skipWsAndComments();
            Token pathTok = readStringToken('"');
            String path = ((String[]) pathTok.value)[0];
            return new Token("INCLUDE", path, l, cl, null);
        }
        if (c == '"') {
            return readStringToken('"');
        }
        if (c == '\'') {
            return readStringToken('\'');
        }
        if (c == '`') {
            return readRawString();
        }
        if (c == '+' || c == '-' || Character.isDigit(c)) {
            return readNumber();
        }
        if (Character.isLetter(c) || c == '_' || c == '$') {
            String word = readBareWord();
            if (word.equals("true")) return new Token("BOOL", true, l, cl, null);
            if (word.equals("false")) return new Token("BOOL", false, l, cl, null);
            if (word.equals("null")) return new Token("NULL", null, l, cl, null);
            return new Token("WORD", word, l, cl, null);
        }

        throw error("unexpected character '" + c + "'");
    }

    private String readBareWord() {
        StringBuilder sb = new StringBuilder();
        while (pos < src.length()) {
            char c = peek(0);
            if (Character.isLetterOrDigit(c) || "_.-/$".indexOf(c) >= 0) {
                sb.append(advance());
            } else {
                break;
            }
        }
        return sb.toString();
    }

    private Token readStringToken(char quote) {
        int l = line, cl = col;
        advance();
        StringBuilder sb = new StringBuilder();
        while (pos < src.length()) {
            char c = peek(0);
            if (c == quote) {
                advance();
                return new Token("STRING", new String[]{sb.toString(), String.valueOf(quote)}, l, cl, null);
            }
            if (c == '\\') {
                advance();
                sb.append(readEscape());
            } else {
                sb.append(advance());
            }
        }
        throw error("unterminated string");
    }

    private Token readRawString() {
        int l = line, cl = col;
        advance();
        StringBuilder sb = new StringBuilder();
        while (pos < src.length()) {
            char c = peek(0);
            if (c == '`') {
                advance();
                return new Token("STRING", new String[]{sb.toString(), "`"}, l, cl, null);
            }
            sb.append(advance());
        }
        throw error("unterminated raw string");
    }

    private char readEscape() {
        char c = peek(0);
        switch (c) {
            case 'n': advance(); return '\n';
            case 't': advance(); return '\t';
            case 'r': advance(); return '\r';
            case 'b': advance(); return '\b';
            case 'f': advance(); return '\f';
            case '\\': advance(); return '\\';
            case '"': advance(); return '"';
            case '\'': advance(); return '\'';
            default: throw error("unknown escape '\\" + c + "'");
        }
    }

    private Token readNumber() {
        int l = line, cl = col;
        StringBuilder sb = new StringBuilder();
        if (peek(0) == '+' || peek(0) == '-') sb.append(advance());

        while (pos < src.length()) {
            char c = peek(0);
            if (Character.isLetterOrDigit(c) || c == '.' || c == '_' || c == '+' || c == '-') {
                if ((c == '+' || c == '-') && sb.length() > 0 &&
                    sb.charAt(sb.length() - 1) != 'e' && sb.charAt(sb.length() - 1) != 'E') {
                    break;
                }
                sb.append(advance());
            } else {
                break;
            }
        }

        String text = sb.toString().replace("_", "");
        if (text.contains(".") || text.contains("e") || text.contains("E")) {
            return new Token("NUMBER", Double.parseDouble(text), l, cl, null);
        }
        return new Token("NUMBER", Long.parseLong(text), l, cl, null);
    }
}