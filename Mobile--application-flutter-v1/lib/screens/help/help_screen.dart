import 'package:flutter/material.dart';

class HelpScreen extends StatelessWidget {
  const HelpScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Help & FAQ')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          _HelpSection(
            title: 'How to Use the Kiosk',
            children: [
              _HelpStep(
                number: 1,
                title: 'Open your QR Code',
                description: 'Tap "My QR Code" in the app to display your personal QR code.',
              ),
              _HelpStep(
                number: 2,
                title: 'Scan at Kiosk',
                description: 'Show your QR code to the kiosk scanner. It will verify your identity.',
              ),
              _HelpStep(
                number: 3,
                title: 'Get Recommendations',
                description: 'The kiosk will display your personalized supplement recommendations.',
              ),
              _HelpStep(
                number: 4,
                title: 'Alternative: Use PIN',
                description: 'No phone? Enter your email and PIN at the kiosk for quick access.',
              ),
            ],
          ),
          const SizedBox(height: 24),
          _HelpSection(
            title: 'Frequently Asked Questions',
            children: [
              _FaqTile(
                question: 'How do I reset my password?',
                answer: 'Go to the login screen, tap "Forgot Password", and enter your email. You\'ll receive a reset link.',
              ),
              _FaqTile(
                question: 'What is a Kiosk PIN?',
                answer: 'A 4-6 digit PIN that lets you log in at any VYTA Kiosk without your phone. Set it from Settings > Set Kiosk PIN.',
              ),
              _FaqTile(
                question: 'How do QR codes work?',
                answer: 'QR codes are generated in the app and expire after 60 seconds for security. Show it at any VYTA Kiosk to log in.',
              ),
              _FaqTile(
                question: 'How do I update my wellness profile?',
                answer: 'Go to Settings > Edit Profile, or tap "Edit Wellness Profile" to retake the assessment.',
              ),
              _FaqTile(
                question: 'Is my data secure?',
                answer: 'Yes. All data is encrypted and stored securely. QR codes expire quickly and PINs are hashed.',
              ),
            ],
          ),
          const SizedBox(height: 24),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                children: [
                  const Text('Still need help?', style: TextStyle(fontWeight: FontWeight.bold, fontSize: 16)),
                  const SizedBox(height: 8),
                  Text('Contact our support team', style: TextStyle(color: Colors.grey.shade600)),
                  const SizedBox(height: 12),
                  SizedBox(
                    width: double.infinity,
                    child: OutlinedButton.icon(
                      onPressed: () {},
                      icon: const Icon(Icons.email_outlined),
                      label: const Text('Contact Support'),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _HelpSection extends StatelessWidget {
  final String title;
  final List<Widget> children;

  const _HelpSection({required this.title, required this.children});

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(title, style: Theme.of(context).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold)),
        const SizedBox(height: 12),
        ...children,
      ],
    );
  }
}

class _HelpStep extends StatelessWidget {
  final int number;
  final String title;
  final String description;

  const _HelpStep({required this.number, required this.title, required this.description});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            width: 32,
            height: 32,
            decoration: BoxDecoration(
              color: Theme.of(context).colorScheme.primary,
              shape: BoxShape.circle,
            ),
            child: Center(
              child: Text('$number', style: const TextStyle(color: Colors.white, fontWeight: FontWeight.bold)),
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(title, style: const TextStyle(fontWeight: FontWeight.w600)),
                const SizedBox(height: 2),
                Text(description, style: TextStyle(color: Colors.grey.shade600, fontSize: 14)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _FaqTile extends StatelessWidget {
  final String question;
  final String answer;

  const _FaqTile({required this.question, required this.answer});

  @override
  Widget build(BuildContext context) {
    return ExpansionTile(
      tilePadding: EdgeInsets.zero,
      title: Text(question, style: const TextStyle(fontWeight: FontWeight.w600)),
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: 12),
          child: Text(answer, style: TextStyle(color: Colors.grey.shade600)),
        ),
      ],
    );
  }
}
