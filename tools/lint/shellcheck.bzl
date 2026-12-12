# Copyright 2026 Taisei Kon
# SPDX-License-Identifier: Apache-2.0

"""A lint aspect that checks shell scripts with ShellCheck.

The aspect visits a filegroup and runs ShellCheck in one action on the files in
it whose names end in .sh or .bash. The ShellCheck aspect of rules_lint checks
every file of the targets that it visits, so it cannot take //:all_files.
"""

_EXTENSIONS = [
    "bash",
    "sh",
]
_MNEMONIC = "ShellCheck"

# The first argument is the report file, and the others are the ShellCheck
# command.
_COMMAND = """\
report="$1"
shift
"$@" >"$report" 2>&1
echo "$?" >"$report.exit_code"
"""

def _shellcheck_aspect_impl(target, ctx):
    if ctx.rule.kind != "filegroup":
        return []

    name = "%s.%s" % (target.label.name, _MNEMONIC)
    report = ctx.actions.declare_file(name + ".out")
    exit_code = ctx.actions.declare_file(name + ".out.exit_code")
    srcs = [f for f in ctx.rule.files.srcs if f.extension in _EXTENSIONS]
    args = ctx.actions.args()
    args.add(report)
    args.add(ctx.executable._shellcheck)
    args.add("--rcfile", ctx.file._config)
    args.add_all(srcs)
    ctx.actions.run_shell(
        arguments = [args],
        command = _COMMAND,
        inputs = srcs + [ctx.file._config],
        mnemonic = _MNEMONIC,
        outputs = [report, exit_code],
        progress_message = "Checking the shell scripts of %{label}",
        tools = [ctx.executable._shellcheck],
    )

    # The lint_test rule of rules_lint reads this output group.
    return [OutputGroupInfo(rules_lint_human = depset([report, exit_code]))]

def lint_shellcheck_aspect(binary, config):
    """Creates a lint aspect that checks the shell scripts of a filegroup.

    Args:
        binary: the label of the ShellCheck program.
        config: the label of the .shellcheckrc file.

    Returns:
        An aspect for the lint_test function of rules_lint.
    """
    return aspect(
        implementation = _shellcheck_aspect_impl,
        attrs = {
            "_config": attr.label(
                allow_single_file = True,
                default = config,
            ),
            "_shellcheck": attr.label(
                cfg = "exec",
                default = binary,
                executable = True,
            ),
        },
    )
