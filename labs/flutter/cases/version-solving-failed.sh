entry=dart/version-solving-failed

cause() {
  # A version that doesn't exist
  sed -i 's/^dependencies:/&\n  http: ^999.0.0/' pubspec.yaml
}

try() {
  flutter pub get
}

fix_2() {
  sed -i 's/http: ^999.0.0/http: any/' pubspec.yaml
}
