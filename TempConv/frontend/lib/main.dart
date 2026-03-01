import 'package:flutter/material.dart';
import 'package:grpc/grpc_web.dart';
import 'src/generated/tempconv.pb.dart';
import 'src/generated/tempconv.pbgrpc.dart';

void main() {
  runApp(const TempConvApp());
}

class TempConvApp extends StatelessWidget {
  const TempConvApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'TempConv',
      theme: ThemeData(
        colorSchemeSeed: Colors.indigo,
        useMaterial3: true,
        brightness: Brightness.dark,
        inputDecorationTheme: InputDecorationTheme(
          filled: true,
          border: OutlineInputBorder(
            borderRadius: BorderRadius.circular(12),
            borderSide: BorderSide.none,
          ),
          enabledBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(12),
            borderSide: BorderSide.none,
          ),
          focusedBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(12),
            borderSide: const BorderSide(color: Colors.indigo, width: 2),
          ),
        ),
        cardTheme: CardThemeData(
          elevation: 0,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(20),
            side: BorderSide(color: Colors.grey.withOpacity(0.2)),
          ),
        ),
      ),
      home: const TempConvPage(),
      debugShowCheckedModeBanner: false,
    );
  }
}

class TempConvPage extends StatefulWidget {
  const TempConvPage({super.key});

  @override
  State<TempConvPage> createState() => _TempConvPageState();
}

enum TempUnit { celsius, fahrenheit }

class _TempConvPageState extends State<TempConvPage> {
  final _tempController = TextEditingController();
  String _result = '';
  TempUnit _selectedUnit = TempUnit.celsius;
  bool _isLoading = false;

  final String _backendUrl = const String.fromEnvironment('API_BASE_URL',
      defaultValue: 'http://localhost:8080');

  late GrpcWebClientChannel _channel;
  late TempConvServiceClient _client;

  @override
  void initState() {
    super.initState();
    _initGrpcClient();
  }

  void _initGrpcClient() {
    _channel = GrpcWebClientChannel.xhr(Uri.parse(_backendUrl));
    _client = TempConvServiceClient(_channel);
  }

  Future<void> _convert() async {
    final input = double.tryParse(_tempController.text);
    if (input == null) {
      setState(() => _result = 'Please enter a valid number');
      return;
    }

    setState(() {
      _isLoading = true;
      _result = '';
    });

    try {
      if (_selectedUnit == TempUnit.celsius) {
        final response =
            await _client.celsiusToFahrenheit(TempRequest(value: input));
        setState(() =>
            _result = '${response.input}°C = ${response.output.toStringAsFixed(2)}°F');
      } else {
        final response =
            await _client.fahrenheitToCelsius(TempRequest(value: input));
        setState(() =>
            _result = '${response.input}°F = ${response.output.toStringAsFixed(2)}°C');
      }
    } catch (e) {
      setState(() => _result = 'Error connecting to backend');
    } finally {
      setState(() => _isLoading = false);
    }
  }

  @override
  void dispose() {
    _tempController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('TempConv',
            style: TextStyle(fontWeight: FontWeight.bold, letterSpacing: 1.1)),
        centerTitle: true,
      ),
      body: Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(24.0),
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 450),
            child: Column(
              children: [
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(32.0),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        SegmentedButton<TempUnit>(
                          segments: const [
                            ButtonSegment(
                                value: TempUnit.celsius,
                                label: Text('Celsius'),
                                icon: Icon(Icons.thermostat)),
                            ButtonSegment(
                                value: TempUnit.fahrenheit,
                                label: Text('Fahrenheit'),
                                icon: Icon(Icons.device_thermostat)),
                          ],
                          selected: {_selectedUnit},
                          onSelectionChanged: (newSelection) {
                            setState(() {
                              _selectedUnit = newSelection.first;
                              _result = '';
                            });
                          },
                          showSelectedIcon: false,
                        ),
                        const SizedBox(height: 32),
                        TextField(
                          controller: _tempController,
                          textAlign: TextAlign.center,
                          style: const TextStyle(fontSize: 24),
                          decoration: InputDecoration(
                            labelText: 'Enter Temperature',
                            hintText: '0.0',
                            suffixText:
                                _selectedUnit == TempUnit.celsius ? '°C' : '°F',
                          ),
                          keyboardType: const TextInputType.numberWithOptions(
                              decimal: true),
                          onSubmitted: (_) => _convert(),
                        ),
                        const SizedBox(height: 32),
                        SizedBox(
                          height: 54,
                          child: FilledButton(
                            onPressed: _isLoading ? null : _convert,
                            child: _isLoading
                                ? const SizedBox(
                                    height: 20,
                                    width: 20,
                                    child: CircularProgressIndicator(
                                        strokeWidth: 2, color: Colors.white),
                                  )
                                : Text(
                                    'Convert to ${_selectedUnit == TempUnit.celsius ? 'Fahrenheit' : 'Celsius'}',
                                    style: const TextStyle(fontSize: 16),
                                  ),
                          ),
                        ),
                        if (_result.isNotEmpty) ...[
                          const SizedBox(height: 32),
                          Container(
                            padding: const EdgeInsets.all(20),
                            decoration: BoxDecoration(
                              color: Theme.of(context)
                                  .colorScheme
                                  .primaryContainer
                                  .withOpacity(0.3),
                              borderRadius: BorderRadius.circular(12),
                            ),
                            child: Text(
                              _result,
                              textAlign: TextAlign.center,
                              style: Theme.of(context)
                                  .textTheme
                                  .headlineSmall
                                  ?.copyWith(
                                    color: Theme.of(context)
                                        .colorScheme
                                        .onPrimaryContainer,
                                    fontWeight: FontWeight.bold,
                                  ),
                            ),
                          ),
                        ],
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 24),
                Opacity(
                  opacity: 0.5,
                  child: Text(
                    'Connected to: $_backendUrl',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}