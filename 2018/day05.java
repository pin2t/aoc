import static java.lang.Math.min;
import static java.lang.System.out;

void main() throws IOException {
    var poly = new BufferedReader(new InputStreamReader(System.in)).readLine();
    var shortest = poly.length();
    for (int i = 0; i < 26; i++) {
        var r = new char[poly.length()];
        var rl = 0;
        for (int j = 0; j < poly.length(); j++) {
            var c = poly.charAt(j);
            if (c != (char)('a' + i) && c != (char)('A' + i)) {
                r[rl++] = c;
            }
        }
        shortest = min(shortest, reactLen(new String(r, 0, rl)));
    }
    out.println(reactLen(poly) + " " + shortest);
}

int reactLen(String poly) {
    var p = poly.toCharArray();
    var pl = p.length;
    var red = new char[p.length];
    var redl = 0;
    while (true) {
        redl = 0;
        int i = 0;
        for (;i < pl - 1; i++) {
            if (p[i] != p[i + 1] && (p[i] - 'a' == p[i + 1] - 'A' || p[i] - 'A' == p[i + 1] - 'a')) {
                i++;
            } else {
                red[redl++] = p[i];
            }
        }
        if (i < pl) { red[redl++] = p[i]; }
        if (redl == pl) break;
        var tmp = red; red = p; p = tmp;
        pl = redl;
    }
    return pl;
}