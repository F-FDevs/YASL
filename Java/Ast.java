import java.util.ArrayList;
import java.util.List;

public class Ast {
    public static abstract class Node {}

    public static class StringNode extends Node {
        public String value;
        public String style;
        public StringNode(String value, String style) {
            this.value = value;
            this.style = style;
        }
    }

    public static class IntNode extends Node {
        public long value;
        public IntNode(long value) { this.value = value; }
    }

    public static class FloatNode extends Node {
        public double value;
        public FloatNode(double value) { this.value = value; }
    }

    public static class BoolNode extends Node {
        public boolean value;
        public BoolNode(boolean value) { this.value = value; }
    }

    public static class NullNode extends Node {}

    public static class ArrayNode extends Node {
        public List<Node> items = new ArrayList<>();
    }

    public static class ObjectNode extends Node {
        public List<Entry> entries = new ArrayList<>();
    }

    public static class AnchorNode extends Node {
        public String name;
        public Node value;
        public AnchorNode(String name, Node value) {
            this.name = name;
            this.value = value;
        }
    }

    public static class RefNode extends Node {
        public String name;
        public RefNode(String name) { this.name = name; }
    }

    public static class IncludeNode extends Node {
        public String path;
        public IncludeNode(String path) { this.path = path; }
    }

    public static class Entry {
        public String key;
        public String keyStyle;
        public Node value;
        public String comment;
        public int line;
        public int col;

        public Entry(String key, String keyStyle, Node value, String comment, int line, int col) {
            this.key = key;
            this.keyStyle = keyStyle;
            this.value = value;
            this.comment = comment;
            this.line = line;
            this.col = col;
        }
    }

    public static class Document {
        public List<Entry> entries = new ArrayList<>();
        public String comment;
    }
}