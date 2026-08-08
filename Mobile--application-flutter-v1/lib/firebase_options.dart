import 'package:firebase_core/firebase_core.dart' show FirebaseOptions;
import 'package:flutter/foundation.dart'
    show defaultTargetPlatform, TargetPlatform;

class DefaultFirebaseOptions {
  static FirebaseOptions get currentPlatform {
    switch (defaultTargetPlatform) {
      case TargetPlatform.android:
        return android;
      case TargetPlatform.iOS:
        return ios;
      default:
        throw UnsupportedError('Unsupported platform');
    }
  }

  static const FirebaseOptions android = FirebaseOptions(
    apiKey: 'AIzaSyCHuCa_MTJeMyCG-yZhw0XL6qL_UmkfBCc',
    appId: '1:525227640032:android:20d1ed8c6033c059c13c85',
    messagingSenderId: '525227640032',
    projectId: 'vyta-5784c',
    storageBucket: 'vyta-5784c.firebasestorage.app',
  );

  static const FirebaseOptions ios = FirebaseOptions(
    apiKey: 'YOUR_IOS_API_KEY',
    appId: 'YOUR_IOS_APP_ID',
    messagingSenderId: '525227640032',
    projectId: 'vyta-5784c',
    storageBucket: 'vyta-5784c.firebasestorage.app',
    iosBundleId: 'com.vyta.vyta_mobile',
  );
}
