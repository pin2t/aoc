import static java.lang.System.in;
import static java.lang.System.out;

void main() {
    var before = new HashMap<Character, List<Character>>();
    var PTN = Pattern.compile("Step\\s?(.).*?step\\s?(.).*?");
    new BufferedReader(new InputStreamReader(in)).lines().forEach(l -> {
        var m = PTN.matcher(l);
        if (!m.matches()) throw new RuntimeException("incorrect input " + l);
        before.computeIfAbsent(m.group(2).charAt(0), k -> new ArrayList<>()).add(m.group(1).charAt(0));
    });
    var steps = new HashSet<>(before.keySet());
    before.forEach((_, _steps) -> steps.addAll(_steps));
    var osteps = new ArrayList<>(steps.stream().sorted().toList());
    var completed = new HashSet<Character>();
    Supplier<Optional<Character>> pick = () -> osteps.stream()
        .filter(s -> completed.containsAll(before.getOrDefault(s, Collections.emptyList())))
        .findFirst();
    while (!osteps.isEmpty()) {
        var c = pick.get().get();
        completed.add(c);
        osteps.remove(c);
        out.print(c);
    }
    var t = 0;
    var wsteps = new char[]{EMPTY, EMPTY, EMPTY, EMPTY, EMPTY};
    var wseconds = new int[]{0, 0, 0, 0, 0};
    osteps.addAll(steps.stream().sorted().toList());
    completed.clear();
    for (;completed.size() < steps.size(); t++) {
        for (var i = 0; i < wsteps.length; i++) {
            if (wsteps[i] != EMPTY && --wseconds[i] == 0) {
                completed.add(wsteps[i]);
                wsteps[i] = EMPTY;
            }
        }
        for (var i = 0; i < wsteps.length; i++) {
            if (wsteps[i] != EMPTY) continue;
            var c = pick.get();
            if (!c.isPresent()) continue;
            wsteps[i] = c.get();
            wseconds[i] = (wsteps[i] - 'A') + 61;
            osteps.remove(c.get());
        }
    }
    out.println(" " + (t - 1));
}

public static final char EMPTY = '.';