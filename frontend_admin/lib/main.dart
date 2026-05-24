import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import 'core/auth_provider.dart';
import 'screens/login_screen.dart';
import 'screens/admin_shell.dart';

void main() => runApp(const AdminApp());

class AdminApp extends StatelessWidget {
  const AdminApp({super.key});
  @override
  Widget build(BuildContext context) {
    return ChangeNotifierProvider(
      create: (_) => AdminAuthProvider()..bootstrap(),
      child: MaterialApp(
        title: 'India Betting · Admin',
        debugShowCheckedModeBanner: false,
        theme: ThemeData(
          colorScheme: ColorScheme.fromSeed(
            seedColor: const Color(0xFF1E88E5),
            brightness: Brightness.light,
          ),
          useMaterial3: true,
        ),
        home: const _Root(),
      ),
    );
  }
}

class _Root extends StatelessWidget {
  const _Root();
  @override
  Widget build(BuildContext context) {
    return Consumer<AdminAuthProvider>(builder: (context, a, _) {
      if (!a.loaded) {
        return const Scaffold(
            body: Center(child: CircularProgressIndicator()));
      }
      return a.isLoggedIn ? const AdminShell() : const AdminLoginScreen();
    });
  }
}
