// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
// Read local civil time anew on every check so DST changes and travel are respected.
export const lateNight = (hour:number) => hour>=23||hour<6;
