const message: string = "cloud-build typescript locked validation";
const values: readonly number[] = [2, 3, 5];
const sum: number = values.reduce((total, value) => total + value, 0);
if (sum !== 10) throw new Error(`Unexpected sum: ${sum}`);
console.log(message);
console.log(`sum=${sum}`);
