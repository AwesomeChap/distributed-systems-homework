import 'package:flutter/material.dart';
import '../services/api_service.dart';
import '../utils/card_parser.dart';

class EvaluateTab extends StatefulWidget {
  const EvaluateTab({super.key});

  @override
  State<EvaluateTab> createState() => _EvaluateTabState();
}

class _EvaluateTabState extends State<EvaluateTab> {
  final _handCtrl = TextEditingController();
  final _communityCtrl = TextEditingController();
  String _result = '';
  bool _loading = false;

  Future<void> _evaluate() async {
    setState(() {
      _loading = true;
      _result = '';
    });

    try {
      final hand = parseCards(_handCtrl.text);
      final community = parseCards(_communityCtrl.text);

      final data = await ApiService.evaluate(
        hand: hand,
        community: community,
      );

      if (data.containsKey('error')) {
        setState(() => _result = 'Error: ${data['error']}');
      } else {
        setState(() {
          _result = 'Best Hand: ${(data['bestHand'] as List).join(', ')}\n'
              'Rank: ${data['rank']}';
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
            'Evaluate Hand',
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
              helperText: 'Enter 2 cards',
            ),
          ),
          const SizedBox(height: 20),
          TextField(
            controller: _communityCtrl,
            decoration: const InputDecoration(
              labelText: 'Community Cards',
              hintText: 'e.g. HQ, HJ, HT, S2, D5',
              helperText: 'Enter 3 to 5 cards',
            ),
          ),
          const SizedBox(height: 32),
          SizedBox(
            height: 54,
            child: FilledButton.icon(
              onPressed: _loading ? null : _evaluate,
              icon: _loading
                  ? const SizedBox(
                      width: 20,
                      height: 20,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.search),
              label: const Text('Evaluate', style: TextStyle(fontSize: 16)),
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
    _handCtrl.dispose();
    _communityCtrl.dispose();
    super.dispose();
  }
}