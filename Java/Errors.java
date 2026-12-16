public class Errors {
    public static class YASLParseError extends RuntimeException {
        public int line;
        public int col;

        public YASLParseError(int line, int col, String msg) {
            super("line " + line + ", col " + col + ": " + msg);
            this.line = line;
            this.col = col;
        }
    }
}