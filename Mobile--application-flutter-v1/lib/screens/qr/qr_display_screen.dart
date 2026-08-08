import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:qr_flutter/qr_flutter.dart';
import '../../providers/qr_provider.dart';

class QRDisplayScreen extends ConsumerStatefulWidget {
  const QRDisplayScreen({super.key});

  @override
  ConsumerState<QRDisplayScreen> createState() => _QRDisplayScreenState();
}

class _QRDisplayScreenState extends ConsumerState<QRDisplayScreen> {
  @override
  void initState() {
    super.initState();
    Future.microtask(() async {
      await ref.read(qrProvider.notifier).loadPermanentQr();
      final qrState = ref.read(qrProvider);
      if (!qrState.hasPermanent) {
        ref.read(qrProvider.notifier).generateQr();
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final qrState = ref.watch(qrProvider);

    return Scaffold(
      appBar: AppBar(title: const Text('My QR Code')),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: Column(
          children: [
            // Mode Toggle
            Container(
              decoration: BoxDecoration(
                color: Colors.grey.shade100,
                borderRadius: BorderRadius.circular(12),
              ),
              padding: const EdgeInsets.all(4),
              child: Row(
                children: [
                  Expanded(
                    child: _ModeButton(
                      label: 'Dynamic (60s)',
                      isSelected: !qrState.isPermanent,
                      onTap: () {
                        ref.read(qrProvider.notifier).setMode(permanent: false);
                        if (qrState.token == null) {
                          ref.read(qrProvider.notifier).generateQr();
                        }
                      },
                    ),
                  ),
                  Expanded(
                    child: _ModeButton(
                      label: 'Permanent',
                      isSelected: qrState.isPermanent,
                      onTap: () {
                        ref.read(qrProvider.notifier).setMode(permanent: true);
                        if (qrState.permanentToken == null && !qrState.hasPermanent) {
                          // Don't auto-generate, show create button
                        }
                      },
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 24),

            // QR Display
            if (qrState.isLoading)
              const SizedBox(
                height: 220,
                child: Center(child: CircularProgressIndicator()),
              )
            else if (qrState.isPermanent)
              _buildPermanentQr(qrState)
            else
              _buildDynamicQr(qrState),
          ],
        ),
      ),
    );
  }

  Widget _buildPermanentQr(QrState qrState) {
    if (qrState.hasPermanent && qrState.permanentToken != null) {
      return Column(
        children: [
          Container(
            padding: const EdgeInsets.all(24),
            decoration: BoxDecoration(
              color: Colors.white,
              borderRadius: BorderRadius.circular(16),
              boxShadow: [
                BoxShadow(
                  color: Colors.green.withValues(alpha: 0.1),
                  blurRadius: 20,
                  offset: const Offset(0, 4),
                ),
              ],
            ),
            child: QrImageView(
              data: qrState.permanentToken!,
              version: QrVersions.auto,
              size: 200,
              backgroundColor: Colors.white,
            ),
          ),
          const SizedBox(height: 16),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
            decoration: BoxDecoration(
              color: Colors.green.shade50,
              borderRadius: BorderRadius.circular(20),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(Icons.check_circle, color: Colors.green.shade600, size: 18),
                const SizedBox(width: 8),
                Text(
                  'Permanent QR Active',
                  style: TextStyle(
                    color: Colors.green.shade700,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          if (qrState.permanentCreatedAt != null)
            Text(
              'Created: ${_formatDate(qrState.permanentCreatedAt!)}',
              style: TextStyle(color: Colors.grey.shade600, fontSize: 13),
            ),
          const SizedBox(height: 4),
          Text(
            'Scanned ${qrState.permanentScanCount} time(s)',
            style: TextStyle(color: Colors.grey.shade600, fontSize: 13),
          ),
          if (qrState.permanentLastScannedAt != null) ...[
            const SizedBox(height: 4),
            Text(
              'Last used: ${_formatDate(qrState.permanentLastScannedAt!)}',
              style: TextStyle(color: Colors.grey.shade600, fontSize: 13),
            ),
          ],
          const SizedBox(height: 20),
          OutlinedButton.icon(
            onPressed: () => _showRevokeDialog(context, ref),
            icon: const Icon(Icons.delete_outline, color: Colors.red),
            label: const Text('Revoke QR Code', style: TextStyle(color: Colors.red)),
            style: OutlinedButton.styleFrom(
              side: const BorderSide(color: Colors.red),
            ),
          ),
        ],
      );
    }

    // No permanent QR yet - show create button
    return Column(
      children: [
        Container(
          height: 220,
          width: 220,
          decoration: BoxDecoration(
            color: Colors.grey.shade100,
            borderRadius: BorderRadius.circular(16),
          ),
          child: Center(
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Icon(Icons.qr_code_2, size: 64, color: Colors.grey.shade400),
                const SizedBox(height: 12),
                Text(
                  'No Permanent QR',
                  style: TextStyle(color: Colors.grey.shade600, fontWeight: FontWeight.w500),
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 24),
        ElevatedButton.icon(
          onPressed: () => ref.read(qrProvider.notifier).generatePermanentQr(),
          icon: const Icon(Icons.add),
          label: const Text('Generate Permanent QR'),
          style: ElevatedButton.styleFrom(
            padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 14),
          ),
        ),
        const SizedBox(height: 16),
        Container(
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            color: Theme.of(context).colorScheme.primaryContainer.withValues(alpha: 0.3),
            borderRadius: BorderRadius.circular(12),
          ),
          child: Row(
            children: [
              Icon(Icons.info_outline, color: Theme.of(context).colorScheme.primary),
              const SizedBox(width: 12),
              Expanded(
                child: Text(
                  'A permanent QR code never expires. You can scan it anytime at any VYTA Kiosk. You\'ll still need your PIN for security.',
                  style: TextStyle(fontSize: 13, color: Colors.grey.shade700),
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _buildDynamicQr(QrState qrState) {
    return Column(
      children: [
        const Text(
          'Show this QR code at any VYTA Kiosk to log in instantly.',
          textAlign: TextAlign.center,
          style: TextStyle(fontSize: 15),
        ),
        const SizedBox(height: 24),
        if (qrState.token != null)
          Container(
            padding: const EdgeInsets.all(24),
            decoration: BoxDecoration(
              color: Colors.white,
              borderRadius: BorderRadius.circular(16),
              boxShadow: [
                BoxShadow(
                  color: Colors.black.withValues(alpha: 0.08),
                  blurRadius: 20,
                  offset: const Offset(0, 4),
                ),
              ],
            ),
            child: QrImageView(
              data: qrState.token!,
              version: QrVersions.auto,
              size: 200,
              backgroundColor: Colors.white,
            ),
          )
        else if (qrState.error != null)
          Column(
            children: [
              Icon(Icons.error_outline, size: 64, color: Colors.red.shade300),
              const SizedBox(height: 12),
              Text(qrState.error!, textAlign: TextAlign.center, style: TextStyle(color: Colors.red.shade600)),
            ],
          ),
        const SizedBox(height: 24),
        if (qrState.secondsRemaining > 0)
          Column(
            children: [
              Text(
                'Expires in ${qrState.secondsRemaining}s',
                style: TextStyle(
                  color: qrState.secondsRemaining <= 10 ? Colors.red : Colors.grey.shade600,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 8),
              LinearProgressIndicator(
                value: qrState.secondsRemaining / 60,
                backgroundColor: Colors.grey.shade200,
                borderRadius: BorderRadius.circular(4),
                color: qrState.secondsRemaining <= 10 ? Colors.red : Theme.of(context).colorScheme.primary,
              ),
            ],
          )
        else
          const Text(
            'QR code expired',
            style: TextStyle(color: Colors.red, fontWeight: FontWeight.w600),
          ),
        const SizedBox(height: 20),
        ElevatedButton.icon(
          onPressed: () => ref.read(qrProvider.notifier).generateQr(),
          icon: const Icon(Icons.refresh),
          label: const Text('Refresh QR Code'),
        ),
        const SizedBox(height: 32),
        Container(
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            color: Theme.of(context).colorScheme.primaryContainer.withValues(alpha: 0.3),
            borderRadius: BorderRadius.circular(12),
          ),
          child: Row(
            children: [
              Icon(Icons.info_outline, color: Theme.of(context).colorScheme.primary),
              const SizedBox(width: 12),
              Expanded(
                child: Text(
                  'The QR code expires after 60 seconds for security. Tap refresh to generate a new one.',
                  style: TextStyle(fontSize: 13, color: Colors.grey.shade700),
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  String _formatDate(DateTime date) {
    return '${date.day}/${date.month}/${date.year} ${date.hour}:${date.minute.toString().padLeft(2, '0')}';
  }

  void _showRevokeDialog(BuildContext context, WidgetRef ref) {
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Revoke Permanent QR?'),
        content: const Text(
          'This will permanently delete your QR code. You\'ll need to generate a new one to use the kiosk.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () async {
              Navigator.pop(ctx);
              await ref.read(qrProvider.notifier).revokePermanentQr();
            },
            style: TextButton.styleFrom(foregroundColor: Colors.red),
            child: const Text('Revoke'),
          ),
        ],
      ),
    );
  }
}

class _ModeButton extends StatelessWidget {
  final String label;
  final bool isSelected;
  final VoidCallback onTap;

  const _ModeButton({
    required this.label,
    required this.isSelected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: onTap,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 200),
        padding: const EdgeInsets.symmetric(vertical: 12),
        decoration: BoxDecoration(
          color: isSelected ? Colors.white : Colors.transparent,
          borderRadius: BorderRadius.circular(10),
          boxShadow: isSelected
              ? [
                  BoxShadow(
                    color: Colors.black.withValues(alpha: 0.08),
                    blurRadius: 4,
                    offset: const Offset(0, 2),
                  ),
                ]
              : [],
        ),
        child: Center(
          child: Text(
            label,
            style: TextStyle(
              fontWeight: isSelected ? FontWeight.w600 : FontWeight.w500,
              color: isSelected ? Theme.of(context).colorScheme.primary : Colors.grey.shade600,
            ),
          ),
        ),
      ),
    );
  }
}
