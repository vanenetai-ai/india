import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

/// API 基础地址：可通过 --dart-define=API_BASE=http://x.x.x.x:8080 覆盖
const String kApiBase =
    String.fromEnvironment('API_BASE', defaultValue: 'http://localhost:8080');

class ApiException implements Exception {
  final int statusCode;
  final String message;
  ApiException(this.statusCode, this.message);
  @override
  String toString() => 'ApiException($statusCode): $message';
}

class ApiClient {
  ApiClient._();
  static final ApiClient instance = ApiClient._();

  String? _token;
  String? get token => _token;

  Future<void> loadToken() async {
    final sp = await SharedPreferences.getInstance();
    _token = sp.getString('token');
  }

  Future<void> setToken(String? t) async {
    _token = t;
    final sp = await SharedPreferences.getInstance();
    if (t == null) {
      await sp.remove('token');
    } else {
      await sp.setString('token', t);
    }
  }

  Map<String, String> get _headers {
    final h = {'Content-Type': 'application/json'};
    if (_token != null) h['Authorization'] = 'Bearer $_token';
    return h;
  }

  Uri _u(String path, [Map<String, dynamic>? q]) {
    final uri = Uri.parse('$kApiBase/api/v1$path');
    if (q == null) return uri;
    return uri.replace(queryParameters: q.map((k, v) => MapEntry(k, '$v')));
  }

  Future<Map<String, dynamic>> get(String path,
      [Map<String, dynamic>? q]) async {
    final r = await http.get(_u(path, q), headers: _headers);
    return _decode(r);
  }

  Future<Map<String, dynamic>> post(String path,
      [Map<String, dynamic>? body]) async {
    final r = await http.post(_u(path),
        headers: _headers, body: jsonEncode(body ?? {}));
    return _decode(r);
  }

  Future<Map<String, dynamic>> put(String path,
      [Map<String, dynamic>? body]) async {
    final r = await http.put(_u(path),
        headers: _headers, body: jsonEncode(body ?? {}));
    return _decode(r);
  }

  Map<String, dynamic> _decode(http.Response r) {
    final body = utf8.decode(r.bodyBytes);
    final j = body.isEmpty ? {} : jsonDecode(body);
    if (r.statusCode >= 200 && r.statusCode < 300) {
      return j is Map<String, dynamic> ? j : {'data': j};
    }
    final msg = (j is Map && j['error'] != null) ? j['error'].toString() : body;
    throw ApiException(r.statusCode, msg);
  }
}
