import static java.lang.Integer.parseInt;
import static java.lang.Math.abs;
import static java.lang.System.in;
import static java.lang.System.out;
import static java.util.Comparator.comparingInt;

void main() {
    var points = new BufferedReader(new InputStreamReader(in)).lines().map(Point::new).toList();
    var lu = new Point(points.stream().mapToInt(Point::x).min().getAsInt() - 1, points.stream().mapToInt(Point::y).min().getAsInt() - 1);
    var br = new Point(points.stream().mapToInt(Point::x).max().getAsInt() + 1, points.stream().mapToInt(Point::y).max().getAsInt() + 1);
    var counts = new HashMap<Point, Integer>();
    var reg32 = new HashSet<Point>();
    var onedge = new HashSet<Point>();
    for (var x = lu.x; x <= br.x; x++) {
        for (var y = lu.y; y <= br.y; y++) {
            var p = new Point(x, y);
            var shortest = points.stream().min(comparingInt(a -> a.dist(p))).get();
            counts.merge(shortest, 1, Integer::sum);
            if (x == lu.x || x == br.x || y == lu.y || y == br.y) {
                onedge.add(shortest);
            }
            if (points.stream().mapToInt(pp -> pp.dist(p)).sum() < 10000) {
                reg32.add(p);
            }
        }
    }
    out.printf("%d %d\n", counts.entrySet().stream()
        .filter(p -> !onedge.contains(p.getKey()))
        .mapToLong(Map.Entry::getValue)
        .max().getAsLong(), reg32.size());
}

record Point (int x, int y) {
    static final Pattern PTN = Pattern.compile("(\\d+),\\s?(\\d+)");
    
    public Point(String s) {
        var m = PTN.matcher(s);
        if (!m.matches()) throw new IllegalArgumentException(s);
        this(parseInt(m.group(1)), parseInt(m.group(2)));
    }

    int dist(Point other) { return abs(other.x - this.x) + abs(other.y - this.y); }
}
