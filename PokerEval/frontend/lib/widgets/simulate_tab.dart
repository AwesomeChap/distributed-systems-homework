import 'package:flutter/material.dart';
import '../services/api_service.dart';
import '../utils/card_parser.dart';

class SimulateTab extends StatefulWidget {
  const SimulateTab({super.key});

  @override
  State<SimulateTab> createState() => _SimulateTabState();
}

class _SimulateTabState extends State<SimulateTab> {
  final _handCtrl = TextEditingController();
  final _communityCtrl = TextEditingController();
  final _playersCtrl = TextEditingController(text: '4');
  final _simsCtrl = TextEditingController(text: '10000');
  String _result = '';
  bool _loading = false;

  Future<void> _simulate() async {
    setState(() {
      _loading = true;
      _result = '';
    });

    try {
      final hand = parseCards(_handCtrl.text);
      final communityText = _communityCtrl.text.trim();
      final community =
          communityText.isEmpty ? <String>[] : parseCards(communityText);
      final numPlayers = int.tryParse(_playersCtrl.text) ?? 4;
      final numSimulations = int.tryParse(_simsCtrl.text) ?? 10000;

      final data = await ApiService.simulate(
        hand: hand,
        community: community,
        numPlayers: numPlayers,
        numSimulations: numSimulations,
      );

      if (data.containsKey('error')) {
        setState(() => _result = 'Error: ${data['error']}');
      } else {
        final win = (data['winProbability'] * 100).toStringAsFixed(2);
        final tie = (data['tieProbability'] * 100).toStringAsFixed(2);
        final loss = (data['lossProbability'] * 100).toStringAsFixed(2);
        final sims = data['simulations'];

        setState(() {
          _result = 'WIN:  $win%\n'
              'TIE:  $tie%\n'
              'LOSS: $loss%\n\n'
              'Total Iterations: $sims';
        });
      }
    } catch (e) {
      setState(() => _result = 'Error: $e');
    } finally {
      setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            'Monte Carlo Simulator',
            style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                  fontWeight: FontWeight.w600,
                ),
          ),
          const SizedBox(height: 24),
          TextField(
            controller: _handCtrl,
            decoration: const InputDecoration(
              labelText: 'Hole Cards',
              hintText: 'e.g. HA, HK',
            ),
          ),
          const SizedBox(height: 16),
          TextField(
            controller: _communityCtrl,
            decoration: const InputDecoration(
              labelText: 'Community (Optional)',
              hintText: 'e.g. S3, D7, C2',
            ),
          ),
          const SizedBox(height: 16),
          Row(
            children: [
              Expanded(
                child: TextField(
                  controller: _playersCtrl,
                  keyboardType: TextInputType.number,
                  decoration: const InputDecoration(
                    labelText: 'Players',
                  ),
                ),
              ),
              const SizedBox(width: 16),
              Expanded(
                child: TextField(
                  controller: _simsCtrl,
                  keyboardType: TextInputType.number,
                  decoration: const InputDecoration(
                    labelText: 'Simulations',
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 32),
          SizedBox(
            height: 54,
            child: FilledButton.icon(
              onPressed: _loading ? null : _simulate,
              icon: _loading
                  ? const SizedBox(
                      width: 20,
                      height: 20,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.casino),
              label: const Text('Simulate', style: TextStyle(fontSize: 16)),
            ),
          ),
          if (_result.isNotEmpty) ...[
            const SizedBox(height: 24),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Text(
                  _result,
                  style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                        fontFamily: 'monospace',
                        height: 1.5,
                      ),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }

  @override
  void dispose() {
    _handCtrl.dispose();
    _communityCtrl.dispose();
    _playersCtrl.dispose();
    _simsCtrl.dispose();
    super.dispose();
  }
}