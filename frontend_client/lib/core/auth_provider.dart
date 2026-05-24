import 'package:flutter/foundation.dart';
import 'api_client.dart';

class AuthProvider extends ChangeNotifier {
  bool _loaded = false;
  bool get loaded => _loaded;

  String? _userId;
  String? get userId => _userId;
  bool get isLoggedIn => _userId != null;

  Map<String, dynamic>? _profile;
  Map<String, dynamic>? get profile => _profile;

  Future<void> bootstrap() async {
    await ApiClient.instance.loadToken();
    if (ApiClient.instance.token != null) {
      try {
        final me = await ApiClient.instance.get('/me');
        _profile = me;
        _userId = me['user_id']?.toString();
      } catch (_) {
        await ApiClient.instance.setToken(null);
      }
    }
    _loaded = true;
    notifyListeners();
  }

  Future<void> login(String phone, String password) async {
    final res = await ApiClient.instance.post('/auth/login', {
      'phone': phone,
      'password': password,
      'device_fingerprint': 'flutter-client',
    });
    await ApiClient.instance.setToken(res['token']);
    _userId = res['user_id'];
    final me = await ApiClient.instance.get('/me');
    _profile = me;
    notifyListeners();
  }

  Future<void> register(String phone, String password,
      {String? inviteCode}) async {
    final res = await ApiClient.instance.post('/auth/register', {
      'phone': phone,
      'password': password,
      'invite_code': inviteCode ?? '',
      'device_fingerprint': 'flutter-client',
    });
    await ApiClient.instance.setToken(res['token']);
    _userId = res['user_id'];
    final me = await ApiClient.instance.get('/me');
    _profile = me;
    notifyListeners();
  }

  Future<void> refreshProfile() async {
    if (!isLoggedIn) return;
    _profile = await ApiClient.instance.get('/me');
    notifyListeners();
  }

  Future<void> logout() async {
    await ApiClient.instance.setToken(null);
    _userId = null;
    _profile = null;
    notifyListeners();
  }
}
