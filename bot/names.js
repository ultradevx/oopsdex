// The rules for a name on the thank-you list. The page donate/ uses them, and so does our bot
// (tea.js). internal/gifts/names.go has the same ones for the build, and tests compare them.
const LONGEST = 30;

// clean takes away what nobody sees: too many spaces and invisible characters. In Kurdish, some
// keyboards write "ە" as "ه" with an invisible one.
export const clean = (text) => text.normalize("NFC").replaceAll("ه\u200c", "ە")
  .replace(/[\s\p{Zs}\p{Cc}]+/gu, " ").replace(/[\p{Cf}\p{Default_Ignorable_Code_Point}]/gu, "").replace(/ +/g, " ").trim();

// fits allows letters and numbers of all languages, with simple signs between them. It allows no
// link, nothing invisible, and no letter with a tower of marks.
export function fits(name) {
  return [...name].length <= LONGEST
    && /^[\p{L}\p{N}](?:[\p{L}\p{M}\p{N}.,'’&_!-]| (?! |$))*$/u.test(name)
    && !/\p{Default_Ignorable_Code_Point}|\p{M}{4}|\.(?:\p{N}|[\p{L}\p{M}]{2})/u.test(name);
}
