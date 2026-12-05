// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
import newMcpServer from '../server.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
const start = async () => {
    const transport = new StdioServerTransport();
    const mcpServer = newMcpServer();
    await mcpServer.connect(transport);
};
export default { start };
