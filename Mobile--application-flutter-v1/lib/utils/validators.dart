class Validators {
  static String? email(String? value) {
    if (value == null || value.isEmpty) return 'Email is required';
    final regex = RegExp(r'^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$');
    if (!regex.hasMatch(value)) return 'Enter a valid email';
    return null;
  }

  static String? password(String? value) {
    if (value == null || value.isEmpty) return 'Password is required';
    if (value.length < 8) return 'Password must be at least 8 characters';
    return null;
  }

  static String? confirmPassword(String? value, String password) {
    if (value == null || value.isEmpty) return 'Confirm your password';
    if (value != password) return 'Passwords do not match';
    return null;
  }

  static String? required(String? value, [String field = 'This field']) {
    if (value == null || value.isEmpty) return '$field is required';
    return null;
  }

  static String? age(String? value) {
    if (value == null || value.isEmpty) return 'Age is required';
    final n = int.tryParse(value);
    if (n == null || n < 13 || n > 120) return 'Age must be between 13 and 120';
    return null;
  }

  static String? pin(String? value) {
    if (value == null || value.isEmpty) return 'PIN is required';
    if (!RegExp(r'^\d{4,6}$').hasMatch(value)) return 'PIN must be 4-6 digits';
    return null;
  }

  static String? confirmPasswordPin(String? value, String pin) {
    if (value == null || value.isEmpty) return 'Confirm your PIN';
    if (value != pin) return 'PINs do not match';
    return null;
  }
}
