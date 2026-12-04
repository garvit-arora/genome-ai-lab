export function validatePrivatePDF(bytes: Buffer): boolean {
  return bytes.length >= 100 && bytes.length <= 2_000_000 &&
    bytes.subarray(0, 5).equals(Buffer.from("%PDF-")) &&
    bytes.subarray(-2048).includes(Buffer.from("%%EOF"));
}
