import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../core/auth_provider.dart';
import 'dashboard_screen.dart';
import 'references_screen.dart';
import 'risk_screen.dart';
import 'users_screen.dart';
import 'withdraws_screen.dart';

class AdminShell extends StatefulWidget {
  const AdminShell({super.key});
  @override
  State<AdminShell> createState() => _AdminShellState();
}

class _AdminShellState extends State<AdminShell> {
  int _idx = 0;
  static const _pages = [
    DashboardScreen(),
    RiskScreen(),
    UsersScreen(),
    WithdrawsScreen(),
    ReferencesScreen(),
  ];
  static const _labels = [
    'Dashboard',
    'Risk',
    'Users',
    'Withdraws',
    'References'
  ];
  static const _icons = [
    Icons.dashboard,
    Icons.tune,
    Icons.people,
    Icons.payments,
    Icons.image,
  ];

  @override
  Widget build(BuildContext context) {
    final isWide = MediaQuery.of(context).size.width >= 760;
    final body = _pages[_idx];
    if (isWide) {
      return Scaffold(
        body: Row(
          children: [
            NavigationRail(
              selectedIndex: _idx,
              onDestinationSelected: (i) => setState(() => _idx = i),
              labelType: NavigationRailLabelType.all,
              leading: Padding(
                padding: const EdgeInsets.symmetric(vertical: 16),
                child: Column(
                  children: [
                    const Icon(Icons.shield_moon,
                        color: Color(0xFF1E88E5), size: 32),
                    const SizedBox(height: 6),
                    IconButton(
                      tooltip: 'Logout',
                      icon: const Icon(Icons.logout),
                      onPressed: () =>
                          context.read<AdminAuthProvider>().logout(),
                    ),
                  ],
                ),
              ),
              destinations: List.generate(
                _pages.length,
                (i) => NavigationRailDestination(
                  icon: Icon(_icons[i]),
                  label: Text(_labels[i]),
                ),
              ),
            ),
            const VerticalDivider(width: 1),
            Expanded(child: body),
          ],
        ),
      );
    }
    return Scaffold(
      appBar: AppBar(
        title: Text('Admin · ${_labels[_idx]}'),
        actions: [
          IconButton(
            icon: const Icon(Icons.logout),
            onPressed: () => context.read<AdminAuthProvider>().logout(),
          ),
        ],
      ),
      body: body,
      bottomNavigationBar: NavigationBar(
        selectedIndex: _idx,
        onDestinationSelected: (i) => setState(() => _idx = i),
        destinations: List.generate(
          _pages.length,
          (i) => NavigationDestination(
            icon: Icon(_icons[i]),
            label: _labels[i],
          ),
        ),
      ),
    );
  }
}
