import static java.lang.System.out;

void main() {
    var ns = Arrays.stream(IO.readln().split(" ")).mapToInt(Integer::parseInt).toArray();
    var root = new Node(ns);
    out.printf("%d %d\n", root.sum(), root.value());
}

static class Node {
    List<Node> children;
    int[] meta;

    public Node(int[] ns) {
        var pos = new AtomicInteger(0);
        var n = parse(ns, pos);
        this.children = n.children;
        this.meta = n.meta;
    }

    Node(List<Node> ch, int[] meta) {
        this.children = ch;
        this.meta = meta;
    }

    static Node parse(int[] ns, AtomicInteger pos) {
        var n = ns[pos.getAndIncrement()];
        var len = ns[pos.getAndIncrement()];
        var c = new ArrayList<Node>();
        for (var i = 0; i < n; i++) {
            c.add(parse(ns, pos));
        }
        var m = new int[len];
        for (int i = 0; i < len; i++) {
            m[i] = ns[pos.getAndIncrement()];
        }
        return new Node(c, m);
    }

    int sum() {
        return Arrays.stream(this.meta).sum() + children.stream().mapToInt(Node::sum).sum();
    }

    int value() {
        if (this.children.isEmpty()) return Arrays.stream(this.meta).sum();
        var v = 0;
        for (var i : this.meta) {
            if (i > 0 && i <= this.children.size()) v += this.children.get(i - 1).value();
        }
        return v;
    }
}