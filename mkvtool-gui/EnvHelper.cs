using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Runtime.InteropServices;
using System.Text;

namespace mkvtool
{
    public sealed class EnvCheckResult
    {
        public string? MkvMergePath { get; set; }
        public string? MkvExtractPath { get; set; }
        public string? FfmpegPath { get; set; }
        public bool ExeDirInPath { get; set; }

        public bool MkvToolNixOk => !string.IsNullOrEmpty(MkvMergePath) && !string.IsNullOrEmpty(MkvExtractPath);
        public bool FfmpegOk => !string.IsNullOrEmpty(FfmpegPath);
    }

    public static class EnvHelper
    {
        private static string ExeName(string baseName) =>
            RuntimeInformation.IsOSPlatform(OSPlatform.Windows) ? baseName + ".exe" : baseName;

        public static string? LookPath(string toolName)
        {
            string fileName = ExeName(toolName);
            string pathEnv = Environment.GetEnvironmentVariable("PATH") ?? string.Empty;
            foreach (string raw in pathEnv.Split(Path.PathSeparator, StringSplitOptions.RemoveEmptyEntries))
            {
                string dir = raw.Trim().Trim('"');
                if (string.IsNullOrEmpty(dir))
                    continue;
                try
                {
                    string candidate = Path.Combine(dir, fileName);
                    if (File.Exists(candidate))
                        return candidate;
                }
                catch { }
            }
            return null;
        }

        public static bool IsDirInPath(string dir)
        {
            if (string.IsNullOrWhiteSpace(dir))
                return false;
            string target = AppConfig.NormalizePathKey(dir);
            string pathEnv = Environment.GetEnvironmentVariable("PATH") ?? string.Empty;
            foreach (string raw in pathEnv.Split(Path.PathSeparator, StringSplitOptions.RemoveEmptyEntries))
            {
                string d = raw.Trim().Trim('"');
                if (string.IsNullOrEmpty(d))
                    continue;
                try
                {
                    if (string.Equals(AppConfig.NormalizePathKey(d), target, StringComparison.Ordinal))
                        return true;
                }
                catch { }
            }
            return false;
        }

        public static EnvCheckResult Check()
        {
            return new EnvCheckResult
            {
                MkvMergePath = LookPath("mkvmerge"),
                MkvExtractPath = LookPath("mkvextract"),
                FfmpegPath = LookPath("ffmpeg"),
                ExeDirInPath = IsDirInPath(AppConfig.GetExeDir())
            };
        }

        public static List<string> GetCommonMkvToolNixDirs()
        {
            var list = new List<string>();
            string exeDir = AppConfig.GetExeDir();
            if (!string.IsNullOrEmpty(exeDir))
                list.Add(exeDir);

            if (RuntimeInformation.IsOSPlatform(OSPlatform.Windows))
            {
                AddIfNonEmpty(list, Environment.GetEnvironmentVariable("ProgramFiles"), "MKVToolNix");
                AddIfNonEmpty(list, Environment.GetEnvironmentVariable("ProgramFiles(x86)"), "MKVToolNix");
                AddIfNonEmpty(list, Environment.GetEnvironmentVariable("LOCALAPPDATA"), "Programs", "MKVToolNix");
                AddIfNonEmpty(list, Environment.GetEnvironmentVariable("USERPROFILE"), "scoop", "shims");
                AddIfNonEmpty(list, Environment.GetEnvironmentVariable("ProgramData"), "chocolatey", "bin");
                list.Add(@"C:\MKVToolNix");
            }
            else if (RuntimeInformation.IsOSPlatform(OSPlatform.OSX))
            {
                list.Add("/opt/homebrew/bin");
                list.Add("/usr/local/bin");
            }
            else
            {
                list.Add("/usr/bin");
                list.Add("/usr/local/bin");
                list.Add("/snap/bin");
            }
            return Dedupe(list);
        }

        public static List<string> GetCommonFfmpegDirs()
        {
            var list = new List<string>();
            string exeDir = AppConfig.GetExeDir();
            if (!string.IsNullOrEmpty(exeDir))
                list.Add(exeDir);

            if (RuntimeInformation.IsOSPlatform(OSPlatform.Windows))
            {
                AddIfNonEmpty(list, Environment.GetEnvironmentVariable("ProgramFiles"), "ffmpeg", "bin");
                AddIfNonEmpty(list, Environment.GetEnvironmentVariable("ProgramFiles"), "FFmpeg", "bin");
                AddIfNonEmpty(list, Environment.GetEnvironmentVariable("LOCALAPPDATA"), "Microsoft", "WinGet", "Links");
                AddIfNonEmpty(list, Environment.GetEnvironmentVariable("USERPROFILE"), "scoop", "shims");
                AddIfNonEmpty(list, Environment.GetEnvironmentVariable("ProgramData"), "chocolatey", "bin");
                list.Add(@"C:\ffmpeg\bin");
            }
            else if (RuntimeInformation.IsOSPlatform(OSPlatform.OSX))
            {
                list.Add("/opt/homebrew/bin");
                list.Add("/usr/local/bin");
            }
            else
            {
                list.Add("/usr/bin");
                list.Add("/usr/local/bin");
                list.Add("/snap/bin");
            }
            return Dedupe(list);
        }

        public static string? FindToolDir(string[] toolNames, IEnumerable<string> roots, int maxDepth = 2)
        {
            foreach (string root in roots)
            {
                if (string.IsNullOrWhiteSpace(root) || !Directory.Exists(root))
                    continue;
                if (HasAllTools(root, toolNames))
                    return root;
                if (maxDepth <= 0)
                    continue;
                string? found = SearchSubdirs(root, toolNames, 1, maxDepth);
                if (!string.IsNullOrEmpty(found))
                    return found;
            }
            return null;
        }

        private static string? SearchSubdirs(string dir, string[] toolNames, int depth, int maxDepth)
        {
            try
            {
                foreach (string sub in Directory.EnumerateDirectories(dir))
                {
                    if (HasAllTools(sub, toolNames))
                        return sub;
                    if (depth < maxDepth)
                    {
                        string? nested = SearchSubdirs(sub, toolNames, depth + 1, maxDepth);
                        if (!string.IsNullOrEmpty(nested))
                            return nested;
                    }
                }
            }
            catch { }
            return null;
        }

        public static bool HasAllTools(string dir, string[] toolNames)
        {
            foreach (string t in toolNames)
            {
                if (!File.Exists(Path.Combine(dir, ExeName(t))))
                    return false;
            }
            return true;
        }

        public static List<string> AddDirsToUserPath(IEnumerable<string> dirs, out string? error)
        {
            error = null;
            var added = new List<string>();
            if (!RuntimeInformation.IsOSPlatform(OSPlatform.Windows))
            {
                error = "Automatic user PATH configuration is only supported on Windows.";
                return added;
            }

            try
            {
                string currentUser = Environment.GetEnvironmentVariable("Path", EnvironmentVariableTarget.User) ?? string.Empty;
                var parts = currentUser.Split(';', StringSplitOptions.RemoveEmptyEntries)
                    .Select(p => p.Trim())
                    .Where(p => !string.IsNullOrEmpty(p))
                    .ToList();
                var existing = new HashSet<string>(parts.Select(AppConfig.NormalizePathKey), StringComparer.Ordinal);

                foreach (string raw in dirs)
                {
                    if (string.IsNullOrWhiteSpace(raw))
                        continue;
                    string cleaned = Path.GetFullPath(raw.Trim()).TrimEnd('\\');
                    string key = AppConfig.NormalizePathKey(cleaned);
                    if (!existing.Contains(key))
                    {
                        parts.Add(cleaned);
                        existing.Add(key);
                        added.Add(cleaned);
                    }
                }

                if (added.Count > 0)
                {
                    Environment.SetEnvironmentVariable("Path", string.Join(";", parts), EnvironmentVariableTarget.User);
                }

                // Also update current process PATH immediately so mkvlib sees the tools without restart
                string procPath = Environment.GetEnvironmentVariable("PATH") ?? string.Empty;
                var procParts = procPath.Split(';', StringSplitOptions.RemoveEmptyEntries).ToList();
                var procSet = new HashSet<string>(procParts.Select(AppConfig.NormalizePathKey), StringComparer.Ordinal);
                foreach (string raw in dirs)
                {
                    if (string.IsNullOrWhiteSpace(raw))
                        continue;
                    string cleaned = Path.GetFullPath(raw.Trim()).TrimEnd('\\');
                    if (!procSet.Contains(AppConfig.NormalizePathKey(cleaned)))
                    {
                        procParts.Insert(0, cleaned);
                        procSet.Add(AppConfig.NormalizePathKey(cleaned));
                    }
                }
                Environment.SetEnvironmentVariable("PATH", string.Join(";", procParts));
            }
            catch (Exception ex)
            {
                error = ex.Message;
            }
            return added;
        }

        public static string FormatReport(EnvCheckResult r)
        {
            var sb = new StringBuilder();
            sb.AppendLine("--- Environment Check ---");
            sb.AppendLine(r.MkvToolNixOk
                ? $"[OK] MKVToolNix: {Path.GetDirectoryName(r.MkvMergePath)}"
                : "[MISSING] MKVToolNix (requires mkvmerge & mkvextract)");
            sb.AppendLine(r.FfmpegOk
                ? $"[OK] FFmpeg: {r.FfmpegPath}"
                : "[MISSING] FFmpeg (optional; only needed for test video generation)");
            sb.AppendLine(r.ExeDirInPath
                ? $"[OK] mkvtool folder is in PATH ({AppConfig.GetExeDir()})"
                : $"[NOTICE] mkvtool folder not yet in PATH ({AppConfig.GetExeDir()})");

            if (!r.MkvToolNixOk || !r.FfmpegOk)
            {
                sb.AppendLine();
                sb.AppendLine("Common installation locations & install commands:");
                if (!r.MkvToolNixOk)
                {
                    sb.AppendLine("  MKVToolNix common paths: " + string.Join("; ", GetCommonMkvToolNixDirs()));
                    sb.AppendLine("  Install (Windows): winget install MoritzBunkus.MKVToolNix");
                    sb.AppendLine("  Download: https://mkvtoolnix.download/downloads.html");
                }
                if (!r.FfmpegOk)
                {
                    sb.AppendLine("  FFmpeg common paths: " + string.Join("; ", GetCommonFfmpegDirs()));
                    sb.AppendLine("  Install (Windows): winget install Gyan.FFmpeg");
                    sb.AppendLine("  Download: https://ffmpeg.org/download.html");
                }
                sb.AppendLine("  Tip: If already installed in a custom folder, use \"Locate MKVToolNix...\" or \"Locate FFmpeg...\".");
            }
            return sb.ToString().TrimEnd();
        }

        private static void AddIfNonEmpty(List<string> list, string? root, params string[] sub)
        {
            if (string.IsNullOrWhiteSpace(root))
                return;
            var all = new string[sub.Length + 1];
            all[0] = root;
            Array.Copy(sub, 0, all, 1, sub.Length);
            list.Add(Path.Combine(all));
        }

        private static List<string> Dedupe(List<string> items)
        {
            var seen = new HashSet<string>(StringComparer.Ordinal);
            var res = new List<string>();
            foreach (string item in items)
            {
                string key = AppConfig.NormalizePathKey(item);
                if (!string.IsNullOrEmpty(key) && seen.Add(key))
                    res.Add(item);
            }
            return res;
        }
    }
}
