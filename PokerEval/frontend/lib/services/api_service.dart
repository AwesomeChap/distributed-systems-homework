import 'dart:convert';
import 'package:http/http.dart' as http;

const _apiBaseUrl = String.fromEnvironment(
  'API_BASE_URL',
  defaultValue: '',
);

class ApiService {
  static Future<Map<String, dynamic>> evaluate({
    required List<String> hand,
    required List<String> community,
  }) async {
    final response = await http.post(
      Uri.parse('$_apiBaseUrl/evaluate'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({'hand': hand, 'community': community}),
    );
    return jsonDecode(response.body) as Map<String, dynamic>;
  }

  static Future<Map<String, dynamic>> compare({
    required List<String> hand1,
    required List<String> hand2,
    required List<String> community,
  }) async {
    final response = await http.post(
      Uri.parse('$_apiBaseUrl/compare'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'hand1': hand1,
        'hand2': hand2,
        'community': community,
      }),
    );
    return jsonDecode(response.body) as Map<String, dynamic>;
  }

  static Future<Map<String, dynamic>> simulate({
    required List<String> hand,
    required List<String> community,
    required int numPlayers,
    required int numSimulations,
  }) async {
    final response = await http.post(
      Uri.parse('$_apiBaseUrl/simulate'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'hand': hand,
        'community': community,
        'numPlayers': numPlayers,
        'numSimulations': numSimulations,
      }),
    );
    return jsonDecode(response.body) as Map<String, dynamic>;
  }
}
