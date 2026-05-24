import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../core/api_client.dart';
import '../core/auth_provider.dart';

class RechargeScreen extends StatefulWidget {
  const RechargeScreen({super.key});

  @override
  State<RechargeScreen> createState() => _RechargeScreenState();
}

class _RechargeScreenState extends State<RechargeScreen> {
  final _amountCtl = TextEditingController(text: '100');
  final _withdrawAmountCtl = TextEditingController(text: '50');
  final _withdrawAddrCtl = TextEditingController();
  bool _busy = false;
  String? _msg;
  Map<String, dynamic>? _refStats;

  @override
  void initState() {
    super.initState();
    _loadRef();
  }

  Future<void> _loadRef() async {
    try {
      final r =
          await ApiClient.instance.get('/referral/rewards', {'page_size': 5});
      if (!mounted) return;
      setState(() => _refStats = r);
    } catch (_) {}
  }

  Future<void> _recharge() async {
    setState(() {
      _busy = true;
      _msg = null;
    });
    try {
      await ApiClient.instance.post('/recharge', {
        'amount': double.tryParse(_amountCtl.text) ?? 0,
        'channel': 'demo',
      });
      await context.read<AuthProvider>().refreshProfile();
      await _loadRef();
      setState(() => _msg = 'Recharged successfully');
    } catch (e) {
      setState(() => _msg = e.toString());
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _withdraw() async {
    setState(() {
      _busy = true;
      _msg = null;
    });
    try {
      await ApiClient.instance.post('/withdraw', {
        'amount': double.tryParse(_withdrawAmountCtl.text) ?? 0,
        'address': _withdrawAddrCtl.text.trim(),
      });
      await context.read<AuthProvider>().refreshProfile();
      setState(() => _msg = 'Withdraw submitted, pending approval');
    } catch (e) {
      setState(() => _msg = e.toString());
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final auth = context.watch<AuthProvider>();
    final balance = auth.profile?['balance']?.toString() ?? '-';
    final inviteCode = auth.profile?['invite_code']?.toString() ?? '-';
    return Scaffold(
      appBar: AppBar(title: const Text('Wallet')),
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Text('Balance'),
                    Text('₹ $balance',
                        style: const TextStyle(
                            fontSize: 28, fontWeight: FontWeight.bold)),
                    const Divider(),
                    Row(
                      children: [
                        const Icon(Icons.card_giftcard),
                        const SizedBox(width: 8),
                        Text('My Invite Code: $inviteCode'),
                      ],
                    ),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 16),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Text('Recharge',
                        style: TextStyle(fontWeight: FontWeight.bold)),
                    const SizedBox(height: 8),
                    TextField(
                      controller: _amountCtl,
                      keyboardType: TextInputType.number,
                      decoration: const InputDecoration(
                        prefixText: '₹ ',
                        border: OutlineInputBorder(),
                        labelText: 'Amount',
                      ),
                    ),
                    const SizedBox(height: 8),
                    Wrap(
                      spacing: 8,
                      children: [100, 500, 1000, 5000].map((v) {
                        return ActionChip(
                          label: Text('₹$v'),
                          onPressed: () =>
                              _amountCtl.text = v.toString(),
                        );
                      }).toList(),
                    ),
                    const SizedBox(height: 12),
                    SizedBox(
                      width: double.infinity,
                      child: FilledButton(
                        onPressed: _busy ? null : _recharge,
                        child: const Text('Recharge'),
                      ),
                    ),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 16),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Text('Withdraw',
                        style: TextStyle(fontWeight: FontWeight.bold)),
                    const SizedBox(height: 8),
                    TextField(
                      controller: _withdrawAmountCtl,
                      keyboardType: TextInputType.number,
                      decoration: const InputDecoration(
                        prefixText: '₹ ',
                        border: OutlineInputBorder(),
                        labelText: 'Amount',
                      ),
                    ),
                    const SizedBox(height: 8),
                    TextField(
                      controller: _withdrawAddrCtl,
                      decoration: const InputDecoration(
                        border: OutlineInputBorder(),
                        labelText: 'Wallet / UPI / Address',
                      ),
                    ),
                    const SizedBox(height: 12),
                    SizedBox(
                      width: double.infinity,
                      child: OutlinedButton(
                        onPressed: _busy ? null : _withdraw,
                        child: const Text('Withdraw'),
                      ),
                    ),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 16),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Text('Refer & Earn',
                        style: TextStyle(fontWeight: FontWeight.bold)),
                    const SizedBox(height: 4),
                    Text('Total earned: ₹ ${_refStats?['total_amount'] ?? 0}'),
                    Text('Referrals: ${_refStats?['total_count'] ?? 0}'),
                  ],
                ),
              ),
            ),
            if (_msg != null) ...[
              const SizedBox(height: 12),
              Text(_msg!,
                  style: const TextStyle(color: Colors.deepOrange)),
            ],
          ],
        ),
      ),
    );
  }
}
