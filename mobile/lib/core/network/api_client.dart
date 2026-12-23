import 'package:dio/dio.dart';
import 'package:shared_preferences/shared_preferences.dart';

const _kApiBaseUrlKey = 'api_base_url';
const _kDefaultApiBaseUrl = String.fromEnvironment(
  'API_BASE_URL',
  defaultValue: 'http://10.0.2.2:8080',
);

/// 运行时 API 地址配置（支持 --dart-define 注入与本地持久化覆盖）
class ApiConfig {
  static String _baseUrl = _kDefaultApiBaseUrl;

  static String get baseUrl => _baseUrl;

  static Future<void> init() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      final saved = prefs.getString(_kApiBaseUrlKey)?.trim();
      if (saved != null && saved.isNotEmpty) {
        _baseUrl = _normalize(saved);
      }
    } catch (_) {}
  }

  static Future<void> setBaseUrl(String url) async {
    final normalized = _normalize(url);
    _baseUrl = normalized.isEmpty ? _kDefaultApiBaseUrl : normalized;
    try {
      final prefs = await SharedPreferences.getInstance();
      if (normalized.isEmpty) {
        await prefs.remove(_kApiBaseUrlKey);
      } else {
        await prefs.setString(_kApiBaseUrlKey, _baseUrl);
      }
    } catch (_) {}
  }

  static String _normalize(String url) =>
      url.trim().replaceAll(RegExp(r'/+$'), '');
}

/// 简易 API 客户端（内置 401 全局失效回调）
class ApiClient {
  static void Function()? onUnauthorized;

  late final Dio dio;

  ApiClient({String? token}) {
    dio = Dio(
      BaseOptions(
        baseUrl: ApiConfig.baseUrl,
        connectTimeout: const Duration(seconds: 10),
        receiveTimeout: const Duration(seconds: 15),
        headers: {
          'Content-Type': 'application/json',
          if (token != null) 'Authorization': 'Bearer $token',
        },
      ),
    );

    dio.interceptors.add(
      InterceptorsWrapper(
        onError: (err, handler) {
          final status = err.response?.statusCode;
          final hasAuth = err.requestOptions.headers.containsKey('Authorization');
          if (status == 401 && hasAuth) {
            onUnauthorized?.call();
          }
          handler.next(err);
        },
      ),
    );
  }

  Future<Map<String, dynamic>> get(String path) async {
    final res = await dio.get(path);
    return Map<String, dynamic>.from(res.data as Map);
  }

  Future<Map<String, dynamic>> post(String path, {Map<String, dynamic>? data}) async {
    final res = await dio.post(path, data: data);
    return Map<String, dynamic>.from(res.data as Map);
  }

  Future<Map<String, dynamic>> put(String path, {Map<String, dynamic>? data}) async {
    final res = await dio.put(path, data: data);
    return Map<String, dynamic>.from(res.data as Map);
  }

  Future<Map<String, dynamic>> patch(String path, {Map<String, dynamic>? data}) async {
    final res = await dio.patch(path, data: data);
    return Map<String, dynamic>.from(res.data as Map);
  }

  Future<Map<String, dynamic>> delete(String path) async {
    final res = await dio.delete(path);
    return Map<String, dynamic>.from(res.data as Map);
  }
}
