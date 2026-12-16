import java.util.List;

public class Serializer {
    private static final int INLINE_THRESHOLD = 60;

    public static String serialize(Ast.Document doc) {
        StringBuilder out = new StringBuilder();
        if (doc.comment != null) {
            out.append(">> ").append(doc.comment).append(" <<\n");
        }
        out.append(emitEntries(doc.entries, 0));
        return out.toString();
    }

    private static String emitEntries(List<Ast.Entry> entries, int indent) {
        StringBuilder out = new StringBuilder();
        String pad = "  ".repeat(indent);

        int keyLen = 0;
        for (Ast.Entry e : entries) {
            if (!e.key.isEmpty()) {
                keyLen = Math.max(keyLen, keyText(e).length());
            }
        }

        for (Ast.Entry e : entries) {
            out.append(emitEntry(e, indent, pad, keyLen));
        }
        return out.toString();
    }

    private static String keyText(Ast.Entry e) {
        return e.keyStyle.equals("bare") ? e.key : "\"" + e.key + "\"";
    }

    private static String emitEntry(Ast.Entry e, int indent, String pad, int keyLen) {
        StringBuilder sb = new StringBuilder();

        if (e.value instanceof Ast.IncludeNode inc) {
            sb.append(pad).append("@include \"").append(inc.path).append("\"");
            if (e.comment != null) sb.append("  >> ").append(e.comment).append(" <<");
            sb.append("\n");
            return sb.toString();
        }

        String key = keyText(e);

        // Always expand objects into block format if it's a direct entry value
        if (e.value instanceof Ast.ObjectNode obj && !canInlineValue(obj, indent)) {
            if (e.comment != null) {
                sb.append(pad).append(">> ").append(e.comment).append(" <<\n");
            }
            sb.append(pad).append(key).append(" {\n");
            sb.append(emitEntries(obj.entries, indent + 1));
            sb.append(pad).append("}\n");
            return sb.toString();
        }

        // If the entry value is an Anchor wrapping an Object, unwrap/format as block
        if (e.value instanceof Ast.AnchorNode anchor && anchor.value instanceof Ast.ObjectNode obj) {
            if (e.comment != null) {
                sb.append(pad).append(">> ").append(e.comment).append(" <<\n");
            }
            sb.append(pad).append(key).append(" &").append(anchor.name).append(" {\n");
            sb.append(emitEntries(obj.entries, indent + 1));
            sb.append(pad).append("}\n");
            return sb.toString();
        }

        String val = e.value != null ? emitValue(e.value, indent, false) : "null";
        String aligned = pad + key + " ".repeat(Math.max(1, keyLen - key.length())) + " : " + val;

        sb.append(aligned);
        if (e.comment != null) sb.append("  >> ").append(e.comment).append(" <<");
        sb.append("\n");
        return sb.toString();
    }

    private static boolean canInlineValue(Ast.ObjectNode obj, int indent) {
        // For top-level or standalone section objects (like defaults, prod), expand them as blocks
        return false;
    }

    private static boolean canInline(Ast.Node node) {
        return emitValue(node, 0, true).length() <= INLINE_THRESHOLD;
    }

    private static String emitValue(Ast.Node node, int indent, boolean inline) {
        if (node instanceof Ast.StringNode s) return emitString(s);
        if (node instanceof Ast.IntNode i) return String.valueOf(i.value);
        if (node instanceof Ast.FloatNode f) return String.valueOf(f.value);
        if (node instanceof Ast.BoolNode b) return b.value ? "true" : "false";
        if (node instanceof Ast.NullNode) return "null";
        if (node instanceof Ast.AnchorNode a) return "&" + a.name + " " + emitValue(a.value, indent, inline);
        if (node instanceof Ast.RefNode r) return "*" + r.name;
        if (node instanceof Ast.IncludeNode inc) return "@include \"" + inc.path + "\"";

        if (node instanceof Ast.ArrayNode arr) {
            if (inline || canInline(arr)) {
                StringBuilder sb = new StringBuilder("[");
                for (int i = 0; i < arr.items.size(); i++) {
                    if (i > 0) sb.append(", ");
                    sb.append(emitValue(arr.items.get(i), indent, true));
                }
                sb.append("]");
                return sb.toString();
            }
            StringBuilder sb = new StringBuilder("[\n");
            for (Ast.Node item : arr.items) {
                sb.append("  ".repeat(indent + 1)).append(emitValue(item, indent + 1, false)).append("\n");
            }
            sb.append("  ".repeat(indent)).append("]");
            return sb.toString();
        }

        if (node instanceof Ast.ObjectNode obj) {
            if (inline || canInline(obj)) {
                StringBuilder sb = new StringBuilder("{");
                for (int i = 0; i < obj.entries.size(); i++) {
                    if (i > 0) sb.append(", ");
                    Ast.Entry e = obj.entries.get(i);
                    sb.append(keyText(e)).append(": ").append(emitValue(e.value, indent, true));
                }
                sb.append("}");
                return sb.toString();
            }
            return "{}";
        }

        return "null";
    }

    private static String emitString(Ast.StringNode s) {
        if (s.style.equals("bare") && isBareOk(s.value)) return s.value;
        if (s.style.equals("`")) return "`" + s.value + "`";
        return "\"" + escape(s.value) + "\"";
    }

    private static boolean isBareOk(String s) {
        if (s.isEmpty()) return false;
        char first = s.charAt(0);
        if (!(Character.isLetter(first) || first == '_')) return false;
        for (char c : s.toCharArray()) {
            if (!(Character.isLetterOrDigit(c) || "_.-/".indexOf(c) >= 0)) return false;
        }
        return true;
    }

    private static String escape(String s) {
        return s.replace("\\", "\\\\")
                .replace("\n", "\\n")
                .replace("\t", "\\t")
                .replace("\r", "\\r")
                .replace("\"", "\\\"");
    }
}