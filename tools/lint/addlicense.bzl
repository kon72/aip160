# Copyright 2026 Taisei Kon
# SPDX-License-Identifier: Apache-2.0

"""A lint aspect that checks license headers with addlicense.

The aspect visits a filegroup and runs `addlicense -check` on its files in one
action. addlicense prints each file that has no header, and it skips the file
types that it does not know.
"""

_MNEMONIC = "Addlicense"

# The first argument is the report file, and the others are the addlicense
# command.
_COMMAND = """\
report="$1"
shift
"$@" >"$report" 2>&1
echo "$?" >"$report.exit_code"
"""

def _addlicense_aspect_impl(target, ctx):
    if ctx.rule.kind != "filegroup":
        return []

    name = "%s.%s" % (target.label.name, _MNEMONIC)
    report = ctx.actions.declare_file(name + ".out")
    exit_code = ctx.actions.declare_file(name + ".out.exit_code")
    srcs = ctx.rule.files.srcs
    args = ctx.actions.args()
    args.add(report)
    args.add(ctx.executable._addlicense)
    args.add("-check")
    args.add_all(ctx.attr._args)
    args.add_all(srcs)
    ctx.actions.run_shell(
        arguments = [args],
        command = _COMMAND,
        inputs = srcs,
        mnemonic = _MNEMONIC,
        outputs = [report, exit_code],
        progress_message = "Checking the license headers of %{label}",
        tools = [ctx.executable._addlicense],
    )

    # The lint_test rule of rules_lint reads this output group.
    return [OutputGroupInfo(rules_lint_human = depset([report, exit_code]))]

def lint_addlicense_aspect(binary, args = []):
    """Creates a lint aspect that checks the license headers of a filegroup.

    Args:
        binary: the label of the addlicense program.
        args: more arguments for addlicense, such as -ignore and a pattern.

    Returns:
        An aspect for the lint_test function of rules_lint.
    """
    return aspect(
        implementation = _addlicense_aspect_impl,
        attrs = {
            "_addlicense": attr.label(
                cfg = "exec",
                default = binary,
                executable = True,
            ),
            "_args": attr.string_list(default = args),
        },
    )
