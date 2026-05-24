import 'package:flutter/material.dart';

import '../core/api_client.dart';

class RiskScreen extends StatefulWidget {
  const RiskScreen({super.key});
  @override
  State<RiskScreen> createState() => _RiskScreenState();
}

class _RiskScreenState extends State<RiskScreen> {
  Map<String, dynamic>? _cfg;
  bool _busy = false;
  String? _msg;

  double _winGoKill = 0.5;
  double _coinBase = 0.48;
  double _userThreshold = 0.55;
  double _circuitRatio = 0.8;
  int _streak = 3;
  bool _cbActive = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await ApiClient.instance.get('/admin/risk/config');
      if (!mounted) return;
      final m = r as Map<String, dynamic>;
      setState(() {
        _cfg = m;
        _winGoKill =
            (m['win_go_kill_rate'] as num?)?.toDouble() ?? 0.5;
        _coinBase =
            (m['coin_toss_base_win_rate'] as num?)?.toDouble() ?? 0.48;
        _userThreshold =
            (m['user_recent_win_rate_threshold'] as num?)?.toDouble() ?? 0.55;
        _circuitRatio =
            (m['circuit_breaker_ratio'] as num?)?.toDouble() ?? 0.8;
        _streak = (m['streak_penalty_threshold'] as num?)?.toInt() ?? 3;
        _cbActive = m['circuit_breaker_active'] == true;
      });
    } catch (e) {
      setState(() => _msg = e.toString());
    }
  }

  Future<void> _save() async {
    setState(() {
      _busy = true;
      _msg = null;
    });
    try {
      await ApiClient.instance.put('/admin/risk/config', {
        'win_go_kill_rate': _winGoKill,
        'coin_toss_base_win_rate': _coinBase,
        'streak_penalty_threshold': _streak,
        'user_recent_win_rate_threshold': _userThreshold,
        'circuit_breaker_ratio': _circuitRatio,
        'circuit_breaker_active': _cbActive,
      });
      setState(() => _msg = 'Saved successfully');
    } catch (e) {
      setState(() => _msg = e.toString());
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_cfg == null) {
      return const Center(child: CircularProgressIndicator());
    }
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text('Win Go - Kill Rate (净利润率下限)',
                    style: TextStyle(fontWeight: FontWeight.bold)),
                Text(
                    'Current: ${(_winGoKill * 100).toStringAsFixed(0)} %  (1% - 95%)'),
                Slider(
                  value: _winGoKill,
                  min: 0.01,
                  max: 0.95,
                  divisions: 94,
                  label: '${(_winGoKill * 100).toStringAsFixed(0)}%',
                  onChanged: (v) => setState(() => _winGoKill = v),
                ),
              ],
            ),
          ),
        ),
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text('Coin Toss - Base Win Rate',
                    style: TextStyle(fontWeight: FontWeight.bold)),
                Text(
                    'Current: ${(_coinBase * 100).toStringAsFixed(1)} %  (45% - 49%)'),
                Slider(
                  value: _coinBase,
                  min: 0.45,
                  max: 0.49,
                  divisions: 40,
                  label: '${(_coinBase * 100).toStringAsFixed(1)}%',
                  onChanged: (v) => setState(() => _coinBase = v),
                ),
              ],
            ),
          ),
        ),
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text('User Recent Win-Rate Penalty Threshold',
                    style: TextStyle(fontWeight: FontWeight.bold)),
                Text(
                    'If a user wins above this rate recently, their win-rate is reduced 10%.'),
                Text(
                    'Current: ${(_userThreshold * 100).toStringAsFixed(0)}%'),
                Slider(
                  value: _userThreshold,
                  min: 0.4,
                  max: 0.9,
                  divisions: 50,
                  label:
                      '${(_userThreshold * 100).toStringAsFixed(0)}%',
                  onChanged: (v) => setState(() => _userThreshold = v),
                ),
                const SizedBox(height: 8),
                Text(
                    'Streak penalty kicks in after $_streak consecutive wins (Coin Toss).'),
                Slider(
                  value: _streak.toDouble(),
                  min: 1,
                  max: 10,
                  divisions: 9,
                  label: '$_streak',
                  onChanged: (v) => setState(() => _streak = v.toInt()),
                ),
              ],
            ),
          ),
        ),
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text('Circuit Breaker (Withdraw / Recharge)',
                    style: TextStyle(fontWeight: FontWeight.bold)),
                Text(
                    'Auto-trigger when daily withdraw / recharge >= ${(_circuitRatio * 100).toStringAsFixed(0)}%'),
                Slider(
                  value: _circuitRatio,
                  min: 0.5,
                  max: 1.0,
                  divisions: 50,
                  label: '${(_circuitRatio * 100).toStringAsFixed(0)}%',
                  onChanged: (v) => setState(() => _circuitRatio = v),
                ),
                SwitchListTile(
                  title: const Text('Circuit Breaker active'),
                  value: _cbActive,
                  onChanged: (v) => setState(() => _cbActive = v),
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 12),
        SizedBox(
          height: 48,
          child: FilledButton.icon(
            onPressed: _busy ? null : _save,
            icon: const Icon(Icons.save),
            label: const Text('Save Configuration'),
          ),
        ),
        if (_msg != null) ...[
          const SizedBox(height: 12),
          Text(_msg!, style: const TextStyle(color: Colors.deepOrange)),
        ],
      ],
    );
  }
}
