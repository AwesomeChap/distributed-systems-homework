import 'package:flutter/material.dart';
import '../services/api_service.dart';
import '../utils/card_parser.dart';

class CompareTab extends StatefulWidget {
  const CompareTab({super.key});

  @override
  State<CompareTab> createState() => _CompareTabState();
}

class _CompareTabState extends State<CompareTab> {
  final _hand1Ctrl = TextEditingController();
  final _hand2Ctrl = TextEditingController();
  final _communityCtrl = TextEditingController();
  String _result = '';
  bool _loading = false;

  Future<void> _compare() async {
    setState(() {
      _loading = true;
      _result = '';
    });

    try {
      final hand1 = parseCards(_hand1Ctrl.text);
      final hand2 = parseCards(_hand2Ctrl.text);
      final community = parseCards(_communityCtrl.text);

      final data = await ApiService.compare(
        hand1: hand1,
        hand2: hand2,
        community: community,
      );

      if (data.containsKey('error')) {
        setState(() => _result = 'Error: ${data['error']}');
      } else {
        final p1 = data['player1'];
        final p2 = data['player2'];
        final winner = data['winner'];
        final winnerText = winner == 0 ? 'It\'s a Tie!' : 'Player $winner Wins!';

        setState(() {
          _result = 'P1: ${(p1['bestHand'] as List).join(', ')} (${p1['rank']})\n'
              'P2: ${(p2['bestHand'] as List).join(', ')} (${p2['rank']})\n\n'
              '$winnerText';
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
            'Compare Hands',
            style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                  fontWeight: FontWeight.w600,
                ),
          ),
          const SizedBox(height: 24),
          TextField(
            controller: _hand1Ctrl,
            decoration: const InputDecoration(
              labelText: 'Player 1 Hand',
              hintText: 'e.g. HA, HK',
            ),
          ),
          const SizedBox(height: 16),
          TextField(
            controller: _hand2Ctrl,
            decoration: const InputDecoration(
              labelText: 'Player 2 Hand',
              hintText: 'e.g. SA, SK',
            ),
          ),
          const SizedBox(height: 16),
          TextField(
            controller: _communityCtrl,
            decoration: const InputDecoration(
              labelText: 'Community Cards',
              hintText: 'e.g. HQ, HJ, HT, S2, D5',
            ),
          ),
          const SizedBox(height: 32),
          SizedBox(
            height: 54,
            child: FilledButton.icon(
              onPressed: _loading ? null : _compare,
              icon: _loading
                  ? const SizedBox(
                      width: 20,
                      height: 20,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.compare_arrows),
              label: const Text('Compare', style: TextStyle(fontSize: 16)),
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
    _hand1Ctrl.dispose();
    _hand2Ctrl.dispose();
    _communityCtrl.dispose();
    super.dispose();
  }
}