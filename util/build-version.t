use strict;
use warnings;
use Test::More;
use File::Temp qw(tempdir);
use Cwd qw(abs_path);
my $resolver = abs_path('util/build-version');
my $dir = tempdir(CLEANUP => 1);
chdir $dir or die $!;
sub git {
    system('git', @_) == 0 or die "git failed";
}
sub versions {
    open my $fh, '-|', $^X, $resolver or die $!;
    local $/;
    return <$fh>;
}
git('init', '-q');
git('config', 'user.name', 'Test');
git('config', 'user.email', 'test@example.com');
open my $fh, '>', 'file' or die $!;
print {$fh} "one\n";
close $fh;
git('add', 'file');
git('commit', '-qm', 'Initial');
like versions(), qr/main.buildCLIVersion=devel-[a-f0-9]+/, 'no CLI tag';
git('update-ref', 'refs/remotes/origin/main', 'HEAD');
like versions(), qr/CLIVersion=v0.0.0\+0-[a-f0-9]+/, 'display baseline';
git('commit', '--allow-empty', '-qm', 'Before CLI release');
like versions(), qr/CLIVersion=v0.0.0\+1-[a-f0-9]+/, 'baseline distance';
git('tag', 'v4.0.1');
git('tag', 'cmd/go-yaml/v0.1.0');
like versions(), qr/CLIVersion=v0.1.0 .*LibraryVersion=v4.0.1/, 'exact tags';
git('tag', 'unrelated-v9.0.0');
like versions(), qr/CLIVersion=v0.1.0 /, 'unrelated tag ignored';
git('commit', '--allow-empty', '-qm', 'Next');
like versions(), qr/CLIVersion=v0.1.0\+1-[a-f0-9]+/, 'later commit';
open $fh, '>>', 'file' or die $!;
print {$fh} "two\n";
close $fh;
like versions(), qr/CLIVersion=\S+-dirty .*LibraryVersion=\S+-dirty/, 'dirty tree';
git('remote', 'add', 'origin', 'https://github.com/yaml/go-yaml');
unlike versions(), qr/(RepositoryURL|ShareBaseURL)=/, 'upstream uses definition URLs';
git('remote', 'set-url', 'origin', 'https://github.com/example/fork');
like versions(), qr/RepositoryURL=https:\/\/github.com\/example\/fork /,
    'fork repository override';
like versions(), qr/ShareBaseURL=https:\/\/example.github.io\/fork\/tui\/ /,
    'fork share override';
{
    local $ENV{SHARE_BASE_URL} = 'https://example.org/cli/';
    like versions(), qr/ShareBaseURL=https:\/\/example.org\/cli\/ /,
        'explicit share override';
}
git('checkout', '--', 'file');
git('init', '-q', 'cmd/go-yaml');
git('-C', 'cmd/go-yaml', 'config', 'user.name', 'Test');
git('-C', 'cmd/go-yaml', 'config', 'user.email', 'test@example.com');
git('-C', 'cmd/go-yaml', 'commit', '--allow-empty', '-qm', 'Import CLI');
git('-C', 'cmd/go-yaml', 'tag', 'v0.2.0');
like versions(), qr/CLIVersion=v0.2.0 .*LibraryVersion=v4.0.1\+1-/,
    'submodule version is independent of the parent tag';
done_testing;
