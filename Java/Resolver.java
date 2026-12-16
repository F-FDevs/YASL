import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class Resolver {
    public static Ast.Document resolve(Ast.Document doc) {
        Map<String, Ast.Node> anchors = new HashMap<>();
        collectAnchors(doc.entries, anchors);
        replaceRefsDoc(doc, anchors);
        return doc;
    }

    private static void collectAnchors(List<Ast.Entry> entries, Map<String, Ast.Node> anchors) {
        for (Ast.Entry e : entries) {
            if (e.value instanceof Ast.AnchorNode a) {
                if (anchors.containsKey(a.name)) {
                    throw new Errors.YASLParseError(e.line, e.col, "duplicate anchor &" + a.name);
                }
                anchors.put(a.name, a.value);
            } else if (e.value instanceof Ast.ObjectNode obj) {
                collectAnchors(obj.entries, anchors);
            } else if (e.value instanceof Ast.ArrayNode arr) {
                collectAnchorsArray(arr, anchors);
            }
        }
    }

    private static void collectAnchorsArray(Ast.ArrayNode arr, Map<String, Ast.Node> anchors) {
        for (Ast.Node item : arr.items) {
            if (item instanceof Ast.AnchorNode a) {
                anchors.put(a.name, a.value);
            } else if (item instanceof Ast.ObjectNode obj) {
                collectAnchors(obj.entries, anchors);
            } else if (item instanceof Ast.ArrayNode sub) {
                collectAnchorsArray(sub, anchors);
            }
        }
    }

    private static void replaceRefsDoc(Ast.Document doc, Map<String, Ast.Node> anchors) {
        for (Ast.Entry e : doc.entries) {
            e.value = replaceRefs(e.value, anchors, e.line, e.col);
        }
    }

    private static Ast.Node replaceRefs(Ast.Node node, Map<String, Ast.Node> anchors, int line, int col) {
        if (node instanceof Ast.RefNode r) {
            if (!anchors.containsKey(r.name)) {
                throw new Errors.YASLParseError(line, col, "undefined anchor *" + r.name);
            }
            return anchors.get(r.name);
        }
        if (node instanceof Ast.AnchorNode a) {
            a.value = replaceRefs(a.value, anchors, line, col);
            return a;
        }
        if (node instanceof Ast.ObjectNode obj) {
            for (Ast.Entry e : obj.entries) {
                e.value = replaceRefs(e.value, anchors, e.line, e.col);
            }
            return obj;
        }
        if (node instanceof Ast.ArrayNode arr) {
            for (int i = 0; i < arr.items.size(); i++) {
                arr.items.set(i, replaceRefs(arr.items.get(i), anchors, line, col));
            }
            return arr;
        }
        return node;
    }
}