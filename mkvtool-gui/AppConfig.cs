using System;
using System.IO;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Text;
using System.Text.Json;
using System.Text.Json.Serialization;

namespace mkvtool
{
    public sealed class AppConfig
    {
        [JsonPropertyName("cacheDir")]
        public string CacheDir { get; set; } = string.Empty;

        [JsonPropertyName("cacheWorkers")]
        public int CacheWorkers { get; set; } = 12;

        [JsonPropertyName("assToPgs")]
        public bool AssToPgs { get; set; } = false;

        [JsonPropertyName("assPgsCoexist")]
        public bool AssPgsCoexist { get; set; } = false;

        [JsonPropertyName("checkMode")]
        public bool CheckMode { get; set; } = true;

        [JsonPropertyName("strictCheck")]
        public bool StrictCheck { get; set; } = true;

        [JsonPropertyName("noFontRename")]
        public bool NoFontRename { get; set; } = false;

        [JsonPropertyName("noOverwrite")]
        public bool NoOverwrite { get; set; } = false;

        [JsonPropertyName("pgsResolution")]
        public string PgsResolution { get; set; } = "1080p";

        [JsonPropertyName("pgsFrameRate")]
        public string PgsFrameRate { get; set; } = "23.976";

        public static string GetExeDir()
        {
            return AppContext.BaseDirectory.TrimEnd(Path.DirectorySeparatorChar, Path.AltDirectorySeparatorChar);
        }

        public static string GetHomeBaseDir()
        {
            string? home = Environment.GetEnvironmentVariable(
                RuntimeInformation.IsOSPlatform(OSPlatform.Windows) ? "USERPROFILE" : "HOME");
            return Path.Join(home ?? ".", ".mkvtool");
        }

        private static bool IsDirWritable(string dir)
        {
            try
            {
                if (string.IsNullOrWhiteSpace(dir))
                    return false;
                Directory.CreateDirectory(dir);
                string probe = Path.Combine(dir, $".mkvtool-write-test-{Guid.NewGuid():N}");
                File.WriteAllBytes(probe, Array.Empty<byte>());
                File.Delete(probe);
                return true;
            }
            catch
            {
                return false;
            }
        }

        public static string GetDefaultCacheDir()
        {
            string exeDir = GetExeDir();
            if (!string.IsNullOrWhiteSpace(exeDir))
            {
                string portable = Path.Combine(exeDir, "caches");
                if (Directory.Exists(portable) || IsDirWritable(exeDir))
                    return portable;
            }
            return Path.Combine(GetHomeBaseDir(), "caches");
        }

        public static string GetConfigPath()
        {
            string exeDir = GetExeDir();
            if (!string.IsNullOrWhiteSpace(exeDir))
            {
                string portable = Path.Combine(exeDir, "config.json");
                if (File.Exists(portable) || IsDirWritable(exeDir))
                    return portable;
            }
            return Path.Combine(GetHomeBaseDir(), "config.json");
        }

        public string ResolveEffectiveCacheDir(out bool fromEnv)
        {
            string? envDir = Environment.GetEnvironmentVariable("MKVTOOL_CACHE_DIR");
            if (!string.IsNullOrWhiteSpace(envDir))
            {
                fromEnv = true;
                return Path.GetFullPath(envDir.Trim());
            }
            fromEnv = false;
            if (!string.IsNullOrWhiteSpace(CacheDir))
                return Path.GetFullPath(CacheDir.Trim());
            return GetDefaultCacheDir();
        }

        public static AppConfig Load()
        {
            try
            {
                string path = GetConfigPath();
                if (File.Exists(path))
                {
                    string json = File.ReadAllText(path, Encoding.UTF8);
                    AppConfig? loaded = JsonSerializer.Deserialize<AppConfig>(json);
                    if (loaded != null)
                    {
                        if (loaded.CacheWorkers <= 0)
                            loaded.CacheWorkers = 12;
                        if (string.IsNullOrWhiteSpace(loaded.PgsResolution))
                            loaded.PgsResolution = "1080p";
                        if (string.IsNullOrWhiteSpace(loaded.PgsFrameRate))
                            loaded.PgsFrameRate = "23.976";
                        return loaded;
                    }
                }
            }
            catch { }
            return new AppConfig();
        }

        public void Save()
        {
            try
            {
                string path = GetConfigPath();
                string? dir = Path.GetDirectoryName(path);
                if (!string.IsNullOrWhiteSpace(dir))
                    Directory.CreateDirectory(dir);
                var opts = new JsonSerializerOptions { WriteIndented = true };
                File.WriteAllText(path, JsonSerializer.Serialize(this, opts), Encoding.UTF8);
            }
            catch { }
        }

        public static string NormalizePathKey(string p)
        {
            if (string.IsNullOrWhiteSpace(p))
                return string.Empty;
            string full = Path.GetFullPath(p.Trim());
            string root = Path.GetPathRoot(full) ?? string.Empty;
            if (full.Length > root.Length)
                full = full.TrimEnd(Path.DirectorySeparatorChar, Path.AltDirectorySeparatorChar);
            if (RuntimeInformation.IsOSPlatform(OSPlatform.Windows))
                full = full.ToLowerInvariant();
            return full;
        }

        public static string Path2MD5(string p)
        {
            string key = NormalizePathKey(p);
            using MD5 md5 = MD5.Create();
            byte[] hash = md5.ComputeHash(Encoding.UTF8.GetBytes(key));
            return Convert.ToHexString(hash).ToLowerInvariant();
        }
    }
}
