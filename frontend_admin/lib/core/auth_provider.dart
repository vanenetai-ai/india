import 'package:flutter/foundation.dart';
import 'api_client.dart';

class AdminAuthProvider extends ChangeNotifier {
  bool _loaded = false;
  bool get loaded => _loaded;

  bool _isAdmin = false;
  bool get isLoggedIn => _isAdmin;

  Map<String, dynamic>? _profile;
  Map<String, dynamic>? get profile => _profile;

  Future<void> bootstrap() async {
    await ApiClient.instance.loadToken();
    if (ApiClient.instance.token != null) {
      try {
        // 探针：尝试拉一次 admin/dashboard，能拉到就认为是 admin
        await ApiClient.instance.get('/admin/dashboard');
        _isAdmin = true;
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
      'device_fingerprint': 'admin-console',
    });
    await ApiClient.instance.setToken(res['token']);
    // 验证管理员权限
    try {
      await ApiClient.instance.get('/admin/dashboard');
      _isAdmin = true;
    } catch (e) {
      await ApiClient.instance.setToken(null);
      _isAdmin = false;
      throw Exception('Not an admin account');
    }
    notifyListeners();
  }

  Future<void> logout() async {
    await ApiClient.instance.setToken(null);
    _isAdmin = false;
    _profile = null;
    notifyListeners();
  }
}
