import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:http/http.dart' as http;

void main() {
  runApp(const PokerHandEvaluatorApp());
}

class PokerHandEvaluatorApp extends StatelessWidget {
  const PokerHandEvaluatorApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Poker Hand Evaluator',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.red),
        useMaterial3: true,
      ),
      home: const HomePage(),
      debugShowCheckedModeBanner: false,
    );
  }
}

class HomePage extends StatefulWidget {
  const HomePage({super.key});

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage>
    with SingleTickerProviderStateMixin {
  late TabController _tabController;

  String get _backendUrl {
    const envUrl = String.fromEnvironment('BACKEND_URL', defaultValue: '');
    if (envUrl.isNotEmpty) return envUrl;
    final uri = Uri.base;
    if (uri.host == 'localhost' || uri.host == '127.0.0.1') {
      return 'http://localhost:8080';
    }
    return '';
  }

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 3, vsync: this);
  }

  @override
  void dispose() {
    _tabController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Poker Hand Evaluator'),
        backgroundColor: Theme.of(context).colorScheme.inversePrimary,
        bottom: TabBar(
          controller: _tabController,
          tabs: const [
            Tab(icon: Icon(Icons.style), text: 'Evaluate'),
            Tab(icon: Icon(Icons.compare_arrows), text: 'Compare'),
            Tab(icon: Icon(Icons.casino), text: 'Simulate'),
          ],
        ),
      ),
      body: TabBarView(
        controller: _tabController,
        children: [
          EvaluateTab(backendUrl: _backendUrl),
          CompareTab(backendUrl: _backendUrl),
          SimulateTab(backendUrl: _backendUrl),
        ],
      ),
    );
  }
}

// ============================================================
// Evaluate Tab
// ============================================================

class EvaluateTab extends StatefulWidget {
  final String backendUrl;
  const EvaluateTab({super.key, required this.backendUrl});

  @override
  State<EvaluateTab> createState() => _EvaluateTabState();
}

class _EvaluateTabState extends State<EvaluateTab> {
  final _hand1 = TextEditingController();
  final _hand2 = TextEditingController();
  final _comm1 = TextEditingController();
  final _comm2 = TextEditingController();
  final _comm3 = TextEditingController();
  final _comm4 = TextEditingController();
  final _comm5 = TextEditingController();
  String? _result;
  String? _error;
  bool _isLoading = false;

  Future<void> _evaluate() async {
    setState(() {
      _isLoading = true;
      _error = null;
      _result = null;
    });

    try {
      final body = jsonEncode({
        'hand': [_hand1.text.toUpperCase(), _hand2.text.toUpperCase()],
        'community': [
          _comm1.text.toUpperCase(),
          _comm2.text.toUpperCase(),
          _comm3.text.toUpperCase(),
          _comm4.text.toUpperCase(),
          _comm5.text.toUpperCase(),
        ],
      });

      final resp = await http.post(
        Uri.parse('${widget.backendUrl}/api/evaluate'),
        headers: {'Content-Type': 'application/json'},
        body: body,
      );

      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        setState(() {
          _result =
              '${data['rank']}\nBest cards: ${(data['best_cards'] as List).join(', ')}';
        });
      } else {
        final data = jsonDecode(resp.body);
        setState(() => _error = data['error'] ?? 'Unknown error');
      }
    } catch (e) {
      setState(() => _error = 'Connection error: $e');
    } finally {
      setState(() => _isLoading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('Your Hole Cards',
              style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          Row(children: [
            Expanded(
                child: _cardField(_hand1, 'Card 1 (e.g. HA)')),
            const SizedBox(width: 8),
            Expanded(
                child: _cardField(_hand2, 'Card 2 (e.g. SK)')),
          ]),
          const SizedBox(height: 16),
          Text('Community Cards',
              style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          Row(children: [
            Expanded(child: _cardField(_comm1, 'Card 1')),
            const SizedBox(width: 8),
            Expanded(child: _cardField(_comm2, 'Card 2')),
            const SizedBox(width: 8),
            Expanded(child: _cardField(_comm3, 'Card 3')),
          ]),
          const SizedBox(height: 8),
          Row(children: [
            Expanded(child: _cardField(_comm4, 'Card 4')),
            const SizedBox(width: 8),
            Expanded(child: _cardField(_comm5, 'Card 5')),
            const Expanded(child: SizedBox()),
          ]),
          const SizedBox(height: 16),
          ElevatedButton(
            onPressed: _isLoading ? null : _evaluate,
            child: _isLoading
                ? const SizedBox(
                    height: 20,
                    width: 20,
                    child: CircularProgressIndicator(strokeWidth: 2))
                : const Text('Evaluate Hand'),
          ),
          const SizedBox(height: 16),
          if (_error != null)
            Card(
              color: Theme.of(context).colorScheme.errorContainer,
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Text(_error!,
                    style: TextStyle(
                        color:
                            Theme.of(context).colorScheme.onErrorContainer)),
              ),
            ),
          if (_result != null)
            Card(
              color: Theme.of(context).colorScheme.primaryContainer,
              child: Padding(
                padding: const EdgeInsets.all(24),
                child: Text(_result!,
                    style: Theme.of(context).textTheme.titleLarge,
                    textAlign: TextAlign.center),
              ),
            ),
          const SizedBox(height: 16),
          Text(
            'Card format: Suit + Rank\n'
            'Suits: H(earts), D(iamonds), C(lubs), S(pades)\n'
            'Ranks: 2-9, T(en), J(ack), Q(ueen), K(ing), A(ce)\n'
            'Examples: HA = Heart Ace, CT = Club Ten, S7 = Spade 7',
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ],
      ),
    );
  }
}

// ============================================================
// Compare Tab
// ============================================================

class CompareTab extends StatefulWidget {
  final String backendUrl;
  const CompareTab({super.key, required this.backendUrl});

  @override
  State<CompareTab> createState() => _CompareTabState();
}

class _CompareTabState extends State<CompareTab> {
  final _p1h1 = TextEditingController();
  final _p1h2 = TextEditingController();
  final _p2h1 = TextEditingController();
  final _p2h2 = TextEditingController();
  final _comm = List.generate(5, (_) => TextEditingController());
  String? _result;
  String? _error;
  bool _isLoading = false;

  Future<void> _compare() async {
    setState(() {
      _isLoading = true;
      _error = null;
      _result = null;
    });

    try {
      final community =
          _comm.map((c) => c.text.toUpperCase()).toList();
      final body = jsonEncode({
        'player1': {
          'hand': [_p1h1.text.toUpperCase(), _p1h2.text.toUpperCase()],
          'community': community,
        },
        'player2': {
          'hand': [_p2h1.text.toUpperCase(), _p2h2.text.toUpperCase()],
          'community': community,
        },
      });

      final resp = await http.post(
        Uri.parse('${widget.backendUrl}/api/compare'),
        headers: {'Content-Type': 'application/json'},
        body: body,
      );

      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        final p1 = data['player1_result'];
        final p2 = data['player2_result'];
        final winner = data['winner'];
        setState(() {
          _result =
              'Winner: ${winner == 'tie' ? 'Tie!' : winner.toString().toUpperCase()}\n\n'
              'Player 1: ${p1['rank']}\n${(p1['best_cards'] as List).join(', ')}\n\n'
              'Player 2: ${p2['rank']}\n${(p2['best_cards'] as List).join(', ')}';
        });
      } else {
        final data = jsonDecode(resp.body);
        setState(() => _error = data['error'] ?? 'Unknown error');
      }
    } catch (e) {
      setState(() => _error = 'Connection error: $e');
    } finally {
      setState(() => _isLoading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('Community Cards',
              style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          Row(children: [
            for (int i = 0; i < 3; i++) ...[
              if (i > 0) const SizedBox(width: 8),
              Expanded(child: _cardField(_comm[i], 'Card ${i + 1}')),
            ]
          ]),
          const SizedBox(height: 8),
          Row(children: [
            Expanded(child: _cardField(_comm[3], 'Card 4')),
            const SizedBox(width: 8),
            Expanded(child: _cardField(_comm[4], 'Card 5')),
            const Expanded(child: SizedBox()),
          ]),
          const SizedBox(height: 16),
          Text('Player 1 Hole Cards',
              style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          Row(children: [
            Expanded(child: _cardField(_p1h1, 'Card 1')),
            const SizedBox(width: 8),
            Expanded(child: _cardField(_p1h2, 'Card 2')),
          ]),
          const SizedBox(height: 16),
          Text('Player 2 Hole Cards',
              style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          Row(children: [
            Expanded(child: _cardField(_p2h1, 'Card 1')),
            const SizedBox(width: 8),
            Expanded(child: _cardField(_p2h2, 'Card 2')),
          ]),
          const SizedBox(height: 16),
          ElevatedButton(
            onPressed: _isLoading ? null : _compare,
            child: _isLoading
                ? const SizedBox(
                    height: 20,
                    width: 20,
                    child: CircularProgressIndicator(strokeWidth: 2))
                : const Text('Compare Hands'),
          ),
          const SizedBox(height: 16),
          if (_error != null)
            Card(
              color: Theme.of(context).colorScheme.errorContainer,
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Text(_error!,
                    style: TextStyle(
                        color:
                            Theme.of(context).colorScheme.onErrorContainer)),
              ),
            ),
          if (_result != null)
            Card(
              color: Theme.of(context).colorScheme.primaryContainer,
              child: Padding(
                padding: const EdgeInsets.all(24),
                child: Text(_result!,
                    style: Theme.of(context).textTheme.titleMedium,
                    textAlign: TextAlign.center),
              ),
            ),
        ],
      ),
    );
  }
}

// ============================================================
// Simulate Tab
// ============================================================

class SimulateTab extends StatefulWidget {
  final String backendUrl;
  const SimulateTab({super.key, required this.backendUrl});

  @override
  State<SimulateTab> createState() => _SimulateTabState();
}

class _SimulateTabState extends State<SimulateTab> {
  final _h1 = TextEditingController();
  final _h2 = TextEditingController();
  final _comm = List.generate(5, (_) => TextEditingController());
  final _players = TextEditingController(text: '4');
  final _sims = TextEditingController(text: '10000');
  String? _result;
  String? _error;
  bool _isLoading = false;

  Future<void> _simulate() async {
    setState(() {
      _isLoading = true;
      _error = null;
      _result = null;
    });

    try {
      final community = _comm
          .map((c) => c.text.toUpperCase())
          .where((c) => c.isNotEmpty)
          .toList();

      final body = jsonEncode({
        'hand': [_h1.text.toUpperCase(), _h2.text.toUpperCase()],
        'community': community,
        'num_players': int.tryParse(_players.text) ?? 4,
        'simulations': int.tryParse(_sims.text) ?? 10000,
      });

      final resp = await http.post(
        Uri.parse('${widget.backendUrl}/api/simulate'),
        headers: {'Content-Type': 'application/json'},
        body: body,
      );

      if (resp.statusCode == 200) {
        final data = jsonDecode(resp.body);
        final winPct = (data['win_probability'] * 100).toStringAsFixed(1);
        final tiePct = (data['tie_probability'] * 100).toStringAsFixed(1);
        setState(() {
          _result =
              'Win Probability: $winPct%\n'
              'Tie Probability: $tiePct%\n'
              'Simulations: ${data['simulations_run']}';
        });
      } else {
        final data = jsonDecode(resp.body);
        setState(() => _error = data['error'] ?? 'Unknown error');
      }
    } catch (e) {
      setState(() => _error = 'Connection error: $e');
    } finally {
      setState(() => _isLoading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('Your Hole Cards',
              style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          Row(children: [
            Expanded(child: _cardField(_h1, 'Card 1 (e.g. HA)')),
            const SizedBox(width: 8),
            Expanded(child: _cardField(_h2, 'Card 2 (e.g. SK)')),
          ]),
          const SizedBox(height: 16),
          Text('Community Cards (optional, 0-5)',
              style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          Row(children: [
            for (int i = 0; i < 3; i++) ...[
              if (i > 0) const SizedBox(width: 8),
              Expanded(child: _cardField(_comm[i], 'Card ${i + 1}')),
            ]
          ]),
          const SizedBox(height: 8),
          Row(children: [
            Expanded(child: _cardField(_comm[3], 'Card 4')),
            const SizedBox(width: 8),
            Expanded(child: _cardField(_comm[4], 'Card 5')),
            const Expanded(child: SizedBox()),
          ]),
          const SizedBox(height: 16),
          Row(children: [
            Expanded(
              child: TextField(
                controller: _players,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(
                  labelText: 'Players (2-10)',
                  border: OutlineInputBorder(),
                ),
              ),
            ),
            const SizedBox(width: 8),
            Expanded(
              child: TextField(
                controller: _sims,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(
                  labelText: 'Simulations',
                  border: OutlineInputBorder(),
                ),
              ),
            ),
          ]),
          const SizedBox(height: 16),
          ElevatedButton(
            onPressed: _isLoading ? null : _simulate,
            child: _isLoading
                ? const SizedBox(
                    height: 20,
                    width: 20,
                    child: CircularProgressIndicator(strokeWidth: 2))
                : const Text('Run Simulation'),
          ),
          const SizedBox(height: 16),
          if (_error != null)
            Card(
              color: Theme.of(context).colorScheme.errorContainer,
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Text(_error!,
                    style: TextStyle(
                        color:
                            Theme.of(context).colorScheme.onErrorContainer)),
              ),
            ),
          if (_result != null)
            Card(
              color: Theme.of(context).colorScheme.primaryContainer,
              child: Padding(
                padding: const EdgeInsets.all(24),
                child: Text(_result!,
                    style: Theme.of(context).textTheme.titleLarge,
                    textAlign: TextAlign.center),
              ),
            ),
        ],
      ),
    );
  }
}

// ============================================================
// Shared card input widget
// ============================================================

Widget _cardField(TextEditingController controller, String hint) {
  return TextField(
    controller: controller,
    textCapitalization: TextCapitalization.characters,
    maxLength: 2,
    decoration: InputDecoration(
      hintText: hint,
      counterText: '',
      border: const OutlineInputBorder(),
      isDense: true,
    ),
  );
}
